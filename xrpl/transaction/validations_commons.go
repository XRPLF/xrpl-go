package transaction

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strconv"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// decodeAddressAccountID returns the AccountID represented by a classic or
// X-address and reports whether the X-address carries a tag.
func decodeAddressAccountID(address types.Address) (accountID []byte, hasTag bool, err error) {
	decoded, err := addresscodec.DecodeAddress(address.String())
	if err != nil {
		return nil, false, err
	}
	return decoded.AccountID[:], decoded.HasTag, nil
}

// validateAccountAddress validates a transaction Account address and rejects
// ACCOUNT_ZERO unless allowZero is true (for consensus pseudo-transactions).
func validateAccountAddress(address types.Address, allowZero bool) (accountID []byte, hasTag bool, err error) {
	accountID, hasTag, err = decodeAddressAccountID(address)
	if err != nil {
		return nil, false, ErrInvalidAccount
	}
	if !allowZero && addresscodec.IsZeroAccountID(accountID) {
		return nil, false, ErrAccountZero
	}
	return accountID, hasTag, nil
}

// DecodeDelegate validates Account and returns the decoded Delegate for a transaction.
// The delegate must be untagged, nonzero and distinct from the submitting account.
func DecodeDelegate(account, delegate types.Address) (addresscodec.DecodedAddress, error) {
	accountID, _, err := validateAccountAddress(account, false)
	if err != nil {
		return addresscodec.DecodedAddress{}, err
	}
	return decodeDelegate(delegate, accountID)
}

func decodeDelegate(delegate types.Address, accountID []byte) (addresscodec.DecodedAddress, error) {
	decoded, err := addresscodec.DecodeAddress(delegate.String())
	if err != nil {
		return addresscodec.DecodedAddress{}, ErrInvalidDelegate
	}
	if addresscodec.IsZeroAccountID(decoded.AccountID[:]) {
		return addresscodec.DecodedAddress{}, ErrDelegateZero
	}
	if decoded.HasTag {
		return addresscodec.DecodedAddress{}, ErrDelegateTagNotAllowed
	}
	if bytes.Equal(decoded.AccountID[:], accountID) {
		return addresscodec.DecodedAddress{}, ErrDelegateAccountConflict
	}
	return decoded, nil
}

// sameAccountAddress compares account identity, ignoring X-address tags and network
// prefixes. Invalid addresses are not equal. Callers retain field-specific address
// validation and tag policies.
func sameAccountAddress(a, b types.Address) bool {
	aID, _, err := decodeAddressAccountID(a)
	if err != nil {
		return false
	}
	bID, _, err := decodeAddressAccountID(b)
	return err == nil && bytes.Equal(aID, bID)
}

func decodeMPTIssuanceID(issuanceID string) ([]byte, bool) {
	idBytes, err := hex.DecodeString(issuanceID)
	if err != nil || len(idBytes) != bctypes.MPTIssuanceIDByteLength {
		return nil, false
	}
	return idBytes, true
}

// mptIssuerAccountID returns the issuer AccountID encoded in the trailing bytes of
// issuanceID. It reports false when issuanceID is not a well-formed MPT issuance ID.
func mptIssuerAccountID(issuanceID string) ([]byte, bool) {
	issuanceIDBytes, ok := decodeMPTIssuanceID(issuanceID)
	if !ok {
		return nil, false
	}

	return issuanceIDBytes[len(issuanceIDBytes)-addresscodec.AccountAddressLength:], true
}

// decodeCounterparty decodes a nonzero counterparty AccountID and compares it
// with accountID. Callers own tag restrictions, self-reference rules, and
// field-specific error wrapping. Identity ignores X-address tags and networks.
func decodeCounterparty(accountID []byte, counterparty types.Address) (counterpartyID []byte, same, hasTag bool, err error) {
	counterpartyID, hasTag, err = decodeAddressAccountID(counterparty)
	if err != nil {
		return nil, false, false, err
	}
	if addresscodec.IsZeroAccountID(counterpartyID) {
		return nil, false, false, ErrZeroAccountID
	}

	return counterpartyID, bytes.Equal(accountID, counterpartyID), hasTag, nil
}

// ValidateOptionalField validates an optional field in the transaction map.
func ValidateOptionalField(tx FlatTransaction, paramName string, checkValidity func(any) bool) error {
	// Check if the field is present in the transaction map.
	if value, ok := tx[paramName]; ok {
		// Check if the field is valid.
		if !checkValidity(value) {
			return ErrTransactionInvalidField{
				Type:  tx.TxType().String(),
				Field: paramName,
			}
		}
	}

	return nil
}

// validateMemos validates the Memos field in the transaction map.
func validateMemos(memoWrapper []types.MemoWrapper) error {
	// loop through each memo and validate it
	for _, memo := range memoWrapper {
		isMemo, err := IsMemo(memo.Memo)
		if !isMemo {
			return err
		}
	}

	return nil
}

// validateSigners checks entries and strict ascending decoded AccountID order.
// Nil and empty lists are allowed here. Callers enforce required list presence.
// Validation never sorts or otherwise changes the supplied signers.
func validateSigners(signers []types.Signer) error {
	return validateSignerList(signers, validateSignerData)
}

// validateSignerList enforces the shared transaction multisigner list bounds
// (at most types.MaxTransactionSigners unique accounts in strict ascending AccountID
// byte order) using validateEntry for per-entry rules.
func validateSignerList(signers []types.Signer, validateEntry func(types.SignerData) ([]byte, error)) error {
	if len(signers) > types.MaxTransactionSigners {
		return errTooManyTransactionSigners
	}
	var previous []byte
	for _, signer := range signers {
		accountID, err := validateEntry(signer.SignerData)
		if err != nil {
			return err
		}
		if previous != nil {
			switch bytes.Compare(previous, accountID) {
			case 0:
				return errDuplicateTransactionSigner
			case 1:
				return errUnsortedTransactionSigners
			}
		}
		previous = accountID
	}
	return nil
}

var (
	maxMPTAmountNumber         = mustParseNumber(strconv.FormatUint(uint64(types.MaxMPTAmount), 10))
	maxRepresentableXRPNumber  = mustParseNumber("100000000000000000.5")
	iouOverflowThresholdNumber = mustParseNumber("9999999999999999.5e80")
)

func mustParseNumber(s string) bctypes.ParsedNumber {
	n, err := bctypes.ParseNumber(s)
	if err != nil {
		panic(err)
	}
	return n
}

func parseXRPLNumber(raw types.XRPLNumber, invalidErr error) (bctypes.ParsedNumber, error) {
	parsed, err := bctypes.ParseNumber(raw.String())
	if err != nil {
		return bctypes.ParsedNumber{}, fmt.Errorf("%w: %w", invalidErr, err)
	}
	return parsed, nil
}

func parseOptionalNonNegativeXRPLNumber(raw *types.XRPLNumber, invalidErr, negativeErr error) error {
	if raw == nil {
		return nil
	}
	parsed, err := parseXRPLNumber(*raw, invalidErr)
	if err != nil {
		return err
	}
	if parsed.Sign() < 0 {
		return negativeErr
	}
	return nil
}

// isNumberRepresentableForAsset mirrors rippled's isRepresentable(Asset, Number)
// for a non-negative ParsedNumber (STAmount::fromNumber + STAmount::canonicalize
// under Number::RoundingMode::ToNearest ties-to-even).
func isNumberRepresentableForAsset(asset ledger.Asset, value bctypes.ParsedNumber) bool {
	switch asset.Kind() {
	case ledger.AssetXRP:
		return value.Cmp(maxRepresentableXRPNumber) <= 0
	case ledger.AssetMPT:
		return value.Cmp(maxMPTAmountNumber) <= 0
	case ledger.AssetIOU:
		return value.Cmp(iouOverflowThresholdNumber) < 0
	default:
		return false
	}
}
