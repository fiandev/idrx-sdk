package idrx

import (
	"fmt"
	"strconv"
	"strings"
)

// ChainInfo describes a blockchain network supported by IDRX.
type ChainInfo struct {
	Name            string
	ChainID         string
	ContractAddress string
	Decimals        int
}

// Supported chain IDs as strings for request payloads.
const (
	ChainPolygon = "137"
	ChainBNB     = "56"
	ChainBase    = "8453"
	ChainCelo    = "42220"
	ChainMonad   = "143"
	ChainKaia    = "8217"
	ChainSolana  = "solana"
)

// SupportedChains maps chain identifiers to their IDRX token contract and decimal precision.
var SupportedChains = map[string]ChainInfo{
	ChainPolygon: {
		Name:            "Polygon",
		ChainID:         ChainPolygon,
		ContractAddress: "0x649a2DA7B28E0D54c13D5eFf95d3A660652742cC",
		Decimals:        0,
	},
	ChainBNB: {
		Name:            "BNB Chain",
		ChainID:         ChainBNB,
		ContractAddress: "0x649a2DA7B28E0D54c13D5eFf95d3A660652742cC",
		Decimals:        0,
	},
	ChainBase: {
		Name:            "Base",
		ChainID:         ChainBase,
		ContractAddress: "0x18Bc5bcC660cf2B9cE3cd51a404aFe1a0cBD3C22",
		Decimals:        2,
	},
	ChainCelo: {
		Name:            "Celo",
		ChainID:         ChainCelo,
		ContractAddress: "0x18Bc5bcC660cf2B9cE3cd51a404aFe1a0cBD3C22",
		Decimals:        2,
	},
	ChainMonad: {
		Name:            "Monad",
		ChainID:         ChainMonad,
		ContractAddress: "0x18Bc5bcC660cf2B9cE3cd51a404aFe1a0cBD3C22",
		Decimals:        2,
	},
	ChainKaia: {
		Name:            "Kaia",
		ChainID:         ChainKaia,
		ContractAddress: "0x18bc5bcc660cf2b9ce3cd51a404afe1a0cbd3c22",
		Decimals:        2,
	},
	ChainSolana: {
		Name:            "Solana",
		ChainID:         ChainSolana,
		ContractAddress: "idrxZcP8xiKkYk6XGD4uz1dxEYCWSgKDHqgjsBbwDur",
		Decimals:        2,
	},
}

const (
	minMintAmountIDR = 20_000
	maxMintAmountIDR = 1_000_000_000
)

// ValidateMintAmount checks that amount satisfies IDRX mint limits (20,000 to 1,000,000,000 IDR)
// and does not exceed the decimal precision supported on chainID.
func ValidateMintAmount(chainID, amount string) error {
	trimmed := strings.TrimSpace(amount)
	if trimmed == "" {
		return fmt.Errorf("idrx: toBeMinted is required")
	}

	val, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return fmt.Errorf("idrx: invalid toBeMinted %q: %w", amount, err)
	}
	if val < minMintAmountIDR || val > maxMintAmountIDR {
		return fmt.Errorf("idrx: toBeMinted must be between %d and %d IDR, got %s", minMintAmountIDR, maxMintAmountIDR, trimmed)
	}

	if info, ok := SupportedChains[strings.ToLower(strings.TrimSpace(chainID))]; ok {
		if _, frac, hasDot := strings.Cut(trimmed, "."); hasDot {
			nonZeroFrac := strings.TrimRight(frac, "0")
			if len(nonZeroFrac) > info.Decimals {
				return fmt.Errorf("idrx: IDRX on chainId %s supports %d decimal place(s), got %s", chainID, info.Decimals, trimmed)
			}
		}
	}

	return nil
}
