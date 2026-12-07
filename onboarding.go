package idrx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Onboard registers a new managed user under the organization via POST /auth/onboarding.
func (c *Client) Onboard(ctx context.Context, req OnboardingRequest) (*OnboardingResponse, error) {
	if req.Email == "" {
		return nil, errors.New("idrx: email is required")
	}
	if req.Fullname == "" {
		return nil, errors.New("idrx: fullname is required")
	}
	if req.Address == "" {
		return nil, errors.New("idrx: address is required")
	}
	if req.IDNumber == "" {
		return nil, errors.New("idrx: idNumber is required")
	}
	if req.IDFile == nil {
		return nil, errors.New("idrx: idFile is required")
	}
	fileName := req.IDFileName
	if fileName == "" {
		fileName = "id-document.png"
	}

	fields := map[string]string{
		"email":    req.Email,
		"fullname": req.Fullname,
		"address":  req.Address,
		"idNumber": req.IDNumber,
	}

	var resp Response[OnboardingResponse]
	if err := c.doMultipart(ctx, "/auth/onboarding", fields, "idFile", fileName, req.IDFile, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListMembers returns all members registered under the organization via GET /auth/members.
func (c *Client) ListMembers(ctx context.Context) ([]Member, error) {
	var resp Response[[]Member]
	if err := c.doJSON(ctx, http.MethodGet, "/auth/members", nil, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// AddBankAccount registers a bank account (and creates its deposit address) via POST /auth/add-bank-account.
func (c *Client) AddBankAccount(ctx context.Context, req AddBankAccountRequest) (*BankAccount, error) {
	if req.BankAccountNumber == "" {
		return nil, errors.New("idrx: bankAccountNumber is required")
	}
	if req.BankCode == "" {
		return nil, errors.New("idrx: bankCode is required")
	}
	if req.BankName == "" {
		return nil, errors.New("idrx: bankName is required")
	}

	var resp Response[BankAccount]
	if err := c.doJSON(ctx, http.MethodPost, "/auth/add-bank-account", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListBankAccounts returns registered bank accounts via GET /auth/get-bank-accounts.
func (c *Client) ListBankAccounts(ctx context.Context) ([]BankAccount, error) {
	var resp Response[[]BankAccount]
	if err := c.doJSON(ctx, http.MethodGet, "/auth/get-bank-accounts", nil, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// DeleteBankAccount deletes a registered bank account via DELETE /auth/delete-bank-account/:bankId.
// Organization keys can pass memberID to delete a bank account belonging to a managed member.
func (c *Client) DeleteBankAccount(ctx context.Context, bankID int64, memberID *int64) error {
	if bankID <= 0 {
		return errors.New("idrx: bankID must be positive")
	}

	var query url.Values
	if memberID != nil {
		query = url.Values{}
		query.Set("memberId", strconv.FormatInt(*memberID, 10))
	}

	path := fmt.Sprintf("/auth/delete-bank-account/%d", bankID)
	var resp Response[any]
	return c.doJSON(ctx, http.MethodDelete, path, query, nil, &resp)
}
