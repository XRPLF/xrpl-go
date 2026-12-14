package transaction

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"strconv"
	"strings"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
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

// maxTransactionSigners is STTx::kMaxMultiSigners in rippled 21890d9d.
// This bounds transaction signatures, independently of SignerListSet entries.
const maxTransactionSigners = 32

// validateSigners checks entries and strict ascending decoded AccountID order.
// Nil and empty lists are allowed here. Callers enforce required list presence.
// Validation never sorts or otherwise changes the supplied signers.
func validateSigners(signers []types.Signer) error {
	return validateSignerList(signers, validateSignerData)
}

// validateSignerList enforces the shared transaction multisigner list bounds
// (at most maxTransactionSigners unique accounts in strict ascending AccountID
// byte order) using validateEntry for per-entry rules.
func validateSignerList(signers []types.Signer, validateEntry func(types.SignerData) ([]byte, error)) error {
	if len(signers) > maxTransactionSigners {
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

// xrplDecimal represents a normalized base-10 decimal value sign * 0.<digits> * 10^exp
// for exact comparisons without IEEE-754 precision loss or large-exponent expansion.
type xrplDecimal struct {
	sign   int
	exp    *big.Int
	digits string
}

var maxMPTAmountDecimal, _ = parseXRPLDecimal(strconv.FormatUint(uint64(types.MaxMPTAmount), 10))

func parseXRPLDecimal(raw string) (xrplDecimal, bool) {
	s := strings.TrimSpace(raw)
	if !typecheck.IsXRPLNumber(s) {
		return xrplDecimal{}, false
	}

	neg := false
	switch s[0] {
	case '-':
		neg = true
		s = s[1:]
	case '+':
		s = s[1:]
	}

	exp := new(big.Int)
	if idx := strings.IndexAny(s, "eE"); idx >= 0 {
		expStr := s[idx+1:]
		s = s[:idx]
		if _, ok := exp.SetString(expStr, 10); !ok {
			return xrplDecimal{}, false
		}
	}

	intPart, fracPart, _ := strings.Cut(s, ".")

	rawDigits := intPart + fracPart
	firstNonZero := 0
	for firstNonZero < len(rawDigits) && rawDigits[firstNonZero] == '0' {
		firstNonZero++
	}
	if firstNonZero == len(rawDigits) {
		return xrplDecimal{sign: 0}, true
	}

	digits := strings.TrimRight(rawDigits[firstNonZero:], "0")
	exp.Add(exp, big.NewInt(int64(len(intPart)-firstNonZero)))

	sign := 1
	if neg {
		sign = -1
	}
	return xrplDecimal{sign: sign, exp: exp, digits: digits}, true
}

func (d xrplDecimal) cmp(other xrplDecimal) int {
	if d.sign != other.sign {
		if d.sign < other.sign {
			return -1
		}
		return 1
	}
	if d.sign == 0 {
		return 0
	}
	magCmp := d.exp.Cmp(other.exp)
	if magCmp == 0 {
		magCmp = strings.Compare(d.digits, other.digits)
	}
	if d.sign < 0 {
		return -magCmp
	}
	return magCmp
}
