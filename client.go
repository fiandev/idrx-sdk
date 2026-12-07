package idrx

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production IDRX API base URL.
	DefaultBaseURL = "https://api.idrx.co"

	// DefaultUserAgent is sent on every request so Cloudflare edge rules do not reject default Go/curl agents.
	DefaultUserAgent = "wabot-idrx-sdk/1.0"

	headerAPIKey    = "idrx-api-key"
	headerSignature = "idrx-api-sig"
	headerTimestamp = "idrx-api-ts"
)

// Option configures a Client instance.
type Option func(*Client)

// WithBaseURL overrides the API base URL (defaults to DefaultBaseURL).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		if trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/"); trimmed != "" {
			c.baseURL = trimmed
		}
	}
}

// WithHTTPClient overrides the underlying *http.Client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithUserAgent overrides the User-Agent header sent on requests.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if trimmed := strings.TrimSpace(ua); trimmed != "" {
			c.userAgent = trimmed
		}
	}
}

// WithClock overrides the clock used to generate request timestamps (useful in tests).
func WithClock(clock func() time.Time) Option {
	return func(c *Client) {
		if clock != nil {
			c.clock = clock
		}
	}
}

// Client is an authenticated HTTP client for the IDRX API.
type Client struct {
	baseURL    string
	apiKey     string
	secretKey  string
	userAgent  string
	httpClient *http.Client
	clock      func() time.Time
}

// NewClient constructs a new IDRX API client with the given API key and base64-encoded secret key.
func NewClient(apiKey, secretKey string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("idrx: apiKey is required")
	}
	if strings.TrimSpace(secretKey) == "" {
		return nil, errors.New("idrx: secretKey is required")
	}

	c := &Client{
		baseURL:    DefaultBaseURL,
		apiKey:     apiKey,
		secretKey:  secretKey,
		userAgent:  DefaultUserAgent,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		clock:      time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c, nil
}

// CreateSignature computes the HMAC-SHA256 base64url (unpadded) signature required by IDRX.
// The secretKey is base64-decoded and used as the HMAC key over timestamp + method + fullURL + body.
func CreateSignature(method, fullURL string, body []byte, timestamp, secretKey string) (string, error) {
	secret, err := decodeBase64Secret(secretKey)
	if err != nil {
		return "", fmt.Errorf("idrx: decode secretKey: %w", err)
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(timestamp))
	mac.Write([]byte(strings.ToUpper(method)))
	mac.Write([]byte(fullURL))
	if len(body) > 0 {
		mac.Write(body)
	}

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func decodeBase64Secret(secretKey string) ([]byte, error) {
	decoded, err := base64.StdEncoding.DecodeString(secretKey)
	if err == nil {
		return decoded, nil
	}
	return base64.RawStdEncoding.DecodeString(secretKey)
}

// APIError represents a non-2xx response returned by the IDRX API.
type APIError struct {
	StatusCode int
	Message    string
	Body       []byte
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("idrx: HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("idrx: HTTP %d", e.StatusCode)
}

// IsUnauthorized reports whether the API returned HTTP 401.
func (e *APIError) IsUnauthorized() bool { return e.StatusCode == http.StatusUnauthorized }

// IsRateLimited reports whether the API returned HTTP 429.
func (e *APIError) IsRateLimited() bool { return e.StatusCode == http.StatusTooManyRequests }

// Response is the standard IDRX JSON envelope.
type Response[T any] struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Data       T      `json:"data"`
}

func (c *Client) buildURL(path string, query url.Values) string {
	full := c.baseURL + path
	if len(query) > 0 {
		full += "?" + query.Encode()
	}
	return full
}

func (c *Client) setAuthHeaders(req *http.Request, method, fullURL string, sigBody []byte) error {
	ts := strconv.FormatInt(c.clock().UnixMilli(), 10)
	sig, err := CreateSignature(method, fullURL, sigBody, ts, c.secretKey)
	if err != nil {
		return err
	}

	req.Header.Set(headerAPIKey, c.apiKey)
	req.Header.Set(headerSignature, sig)
	req.Header.Set(headerTimestamp, ts)
	req.Header.Set("User-Agent", c.userAgent)
	return nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, reqBody any, out any) error {
	var bodyBytes []byte
	var bodyReader io.Reader
	if reqBody != nil {
		var err error
		bodyBytes, err = json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("idrx: marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	fullURL := c.buildURL(path, query)
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return fmt.Errorf("idrx: create request: %w", err)
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if err := c.setAuthHeaders(req, method, fullURL, bodyBytes); err != nil {
		return err
	}

	return c.execute(req, out)
}

func (c *Client) doMultipart(
	ctx context.Context,
	path string,
	fields map[string]string,
	fileField string,
	fileName string,
	fileReader io.Reader,
	out any,
) error {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			return fmt.Errorf("idrx: write form field %q: %w", k, err)
		}
	}

	if fileReader != nil && fileField != "" {
		part, err := writer.CreateFormFile(fileField, fileName)
		if err != nil {
			return fmt.Errorf("idrx: create form file %q: %w", fileField, err)
		}
		if _, err := io.Copy(part, fileReader); err != nil {
			return fmt.Errorf("idrx: copy form file %q: %w", fileField, err)
		}
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("idrx: close multipart writer: %w", err)
	}

	fullURL := c.buildURL(path, nil)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, &buf)
	if err != nil {
		return fmt.Errorf("idrx: create multipart request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Sign using JSON-encoded fields so the signature payload is deterministic.
	sigBody, err := json.Marshal(fields)
	if err != nil {
		return fmt.Errorf("idrx: marshal signature fields: %w", err)
	}
	if err := c.setAuthHeaders(req, http.MethodPost, fullURL, sigBody); err != nil {
		return err
	}

	return c.execute(req, out)
}

func (c *Client) execute(req *http.Request, out any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("idrx: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("idrx: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			Body:       respBytes,
		}
		var errBody struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(respBytes, &errBody) == nil && errBody.Message != "" {
			apiErr.Message = errBody.Message
		}
		return apiErr
	}

	if out != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, out); err != nil {
			return fmt.Errorf("idrx: decode response: %w", err)
		}
	}
	return nil
}
