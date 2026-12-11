// Package txtype centralizes internal transaction type classification shared across xrpl packages.
package txtype

import "github.com/XRPLF/xrpl-go/pkg/typecheck"

const (
	// EnableAmendment is the transaction type name for EnableAmendment pseudo-transactions.
	EnableAmendment = "EnableAmendment"
	// SetFee is the transaction type name for SetFee pseudo-transactions.
	SetFee = "SetFee"
	// UNLModify is the transaction type name for UNLModify pseudo-transactions.
	UNLModify = "UNLModify"

	enableAmendmentCode uint32 = 100
	setFeeCode          uint32 = 101
	unlModifyCode       uint32 = 102
)

// IsPseudoName reports whether name is a consensus-generated pseudo-transaction type name.
func IsPseudoName(name string) bool {
	return name == EnableAmendment || name == SetFee || name == UNLModify
}

// PseudoName returns the canonical pseudo-transaction type name when value
// identifies a consensus-generated pseudo-transaction by name or numeric code.
func PseudoName(value any) (string, bool) {
	if code, ok := typecheck.ToUint32(value); ok {
		switch code {
		case enableAmendmentCode:
			return EnableAmendment, true
		case setFeeCode:
			return SetFee, true
		case unlModifyCode:
			return UNLModify, true
		}
		return "", false
	}
	if name, ok := typecheck.ToString(value); ok && IsPseudoName(name) {
		return name, true
	}
	return "", false
}
