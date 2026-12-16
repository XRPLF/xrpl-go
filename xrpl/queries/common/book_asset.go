//revive:disable:var-naming
package common

import (
	"encoding/hex"
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
)

type bookAssetKey struct {
	kind     ledger.AssetKind
	currency [20]byte
	issuer   [20]byte
	mpt      [24]byte
}

// ValidateBookAsset checks that a book-side asset selector is a valid XRP, issued-currency,
// or MPT asset under xrpld's RPC book rules (book_offers, subscribe, unsubscribe).
func ValidateBookAsset(asset ledger.Asset) error {
	_, err := parseBookAsset(asset)
	return err
}

// ValidateBook validates both sides of an order book selector and rejects identical assets
// after canonical decoding (for example XRP vs 40 hex zeros, or 3-char USD vs 20-byte hex USD
// with the same issuer).
func ValidateBook(takerGets, takerPays ledger.Asset) error {
	getsKey, err := parseBookAsset(takerGets)
	if err != nil {
		return fmt.Errorf("taker_gets: %w", err)
	}
	paysKey, err := parseBookAsset(takerPays)
	if err != nil {
		return fmt.Errorf("taker_pays: %w", err)
	}
	if getsKey == paysKey {
		return ErrIdenticalBookAssets
	}
	return nil
}

func parseBookAsset(asset ledger.Asset) (bookAssetKey, error) {
	if asset.HasConflictingFields() {
		return bookAssetKey{}, ErrConflictingBookAsset
	}

	if asset.MPTIssuanceID != "" {
		mptID, err := parseBookMPTIssuanceID(asset.MPTIssuanceID)
		if err != nil {
			return bookAssetKey{}, err
		}
		return bookAssetKey{kind: ledger.AssetMPT, mpt: mptID}, nil
	}

	if asset.Currency == "" {
		return bookAssetKey{}, fmt.Errorf("%w: missing currency or mpt_issuance_id", ErrInvalidBookAsset)
	}

	isXRP, currencyBytes, err := parseBookCurrency(asset.Currency)
	if err != nil {
		return bookAssetKey{}, err
	}

	if isXRP {
		if asset.Issuer != "" {
			issuerBytes, err := parseBookIssuer(asset.Issuer.String())
			if err != nil || issuerBytes != ([20]byte{}) {
				return bookAssetKey{}, fmt.Errorf("%w: native XRP issuer must be omitted or account zero", ErrInvalidBookAsset)
			}
		}
		return bookAssetKey{kind: ledger.AssetXRP}, nil
	}

	if asset.Issuer == "" {
		return bookAssetKey{}, fmt.Errorf("%w: issued currency requires issuer", ErrInvalidBookAsset)
	}
	issuerBytes, err := parseBookIssuer(asset.Issuer.String())
	if err != nil {
		return bookAssetKey{}, err
	}
	if issuerBytes == ([20]byte{}) {
		return bookAssetKey{}, fmt.Errorf("%w: issued currency issuer cannot be account zero", ErrInvalidBookAsset)
	}
	return bookAssetKey{
		kind:     ledger.AssetIOU,
		currency: currencyBytes,
		issuer:   issuerBytes,
	}, nil
}

func parseBookMPTIssuanceID(id string) ([24]byte, error) {
	var out [24]byte
	if id == "0" {
		return out, nil
	}
	if len(id) != 48 {
		return out, fmt.Errorf("%w: invalid mpt_issuance_id %q", ErrInvalidBookAsset, id)
	}
	decoded, err := hex.DecodeString(id)
	if err != nil {
		return out, fmt.Errorf("%w: invalid mpt_issuance_id %q", ErrInvalidBookAsset, id)
	}
	copy(out[:], decoded)
	return out, nil
}

func parseBookCurrency(currency string) (bool, [20]byte, error) {
	var out [20]byte
	if currency == "XRP" || currency == "0" {
		return true, out, nil
	}
	if len(currency) == 3 {
		for i := range 3 {
			if !isStandardCurrencyChar(currency[i]) {
				return false, out, fmt.Errorf("%w: invalid currency %q", ErrInvalidBookAsset, currency)
			}
		}
		copy(out[12:15], currency)
		return false, out, nil
	}
	if len(currency) == 40 {
		decoded, err := hex.DecodeString(currency)
		if err != nil {
			return false, out, fmt.Errorf("%w: invalid currency %q", ErrInvalidBookAsset, currency)
		}
		copy(out[:], decoded)
		if out == [20]byte{} {
			return true, out, nil
		}
		if isStandardCurrencySlot(out) && out[12] == 'X' && out[13] == 'R' && out[14] == 'P' {
			return false, out, fmt.Errorf("%w: invalid currency %q", ErrInvalidBookAsset, currency)
		}
		return false, out, nil
	}
	return false, out, fmt.Errorf("%w: invalid currency %q", ErrInvalidBookAsset, currency)
}

// isStandardCurrencyChar matches xrpld's UintTypes.cpp allowed 3-character currency alphabet.
func isStandardCurrencyChar(b byte) bool {
	if (b >= '0' && b <= '9') || (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') {
		return true
	}
	switch b {
	case '?', '!', '@', '#', '$', '%', '^', '&', '*', '<', '>', '(', ')', '{', '}', '[', ']', '|':
		return true
	default:
		return false
	}
}

func isStandardCurrencySlot(code [20]byte) bool {
	for i := range 12 {
		if code[i] != 0 {
			return false
		}
	}
	for i := 15; i < 20; i++ {
		if code[i] != 0 {
			return false
		}
	}
	return true
}

func parseBookIssuer(issuer string) ([20]byte, error) {
	var out [20]byte
	if issuer == "0" {
		return out, nil
	}
	if len(issuer) == 40 {
		if decoded, err := hex.DecodeString(issuer); err == nil {
			copy(out[:], decoded)
			return out, nil
		}
	}
	_, accountID, err := addresscodec.DecodeClassicAddressToAccountID(issuer)
	if err != nil || len(accountID) != 20 {
		return out, fmt.Errorf("%w: invalid issuer %q", ErrInvalidBookAsset, issuer)
	}
	copy(out[:], accountID)
	return out, nil
}
