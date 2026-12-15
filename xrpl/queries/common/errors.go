package common

import "errors"

var (
	// ErrInvalidLedgerSpecifier is returned when a ledger specifier string is not one of the
	// named ledger titles (current, validated, closed).
	ErrInvalidLedgerSpecifier = errors.New("invalid ledger specifier")
	// ErrConflictingBookAsset is returned when a book asset selector combines mpt_issuance_id
	// with currency or issuer.
	ErrConflictingBookAsset = errors.New("book asset cannot combine mpt_issuance_id with currency or issuer")
)
