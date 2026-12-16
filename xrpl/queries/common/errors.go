package common

import "errors"

var (
	// ErrInvalidLedgerSpecifier is returned when a ledger specifier string is neither a named
	// ledger title (current, validated, closed) nor an unsigned 32-bit decimal ledger index.
	ErrInvalidLedgerSpecifier = errors.New("invalid ledger specifier")
	// ErrUnsupportedClioLedgerSpecifier is returned when a Clio-only query receives a named ledger
	// specifier other than "validated" (such as "current" or "closed").
	ErrUnsupportedClioLedgerSpecifier = errors.New("clio ledger_index only supports validated or a numeric ledger index")
	// ErrLedgerSelectorAndRange is returned when a request combines ledger_hash or ledger_index
	// with ledger_index_min or ledger_index_max.
	ErrLedgerSelectorAndRange = errors.New("cannot specify ledger_hash or ledger_index with ledger_index_min or ledger_index_max")
	// ErrInvalidLedgerRange is returned when ledger_index_min is greater than ledger_index_max.
	ErrInvalidLedgerRange = errors.New("ledger_index_min cannot be greater than ledger_index_max")
	// ErrInvalidTxHash is returned when a tx lookup hash is neither "0" nor a 64-character hex string.
	ErrInvalidTxHash = errors.New("tx: transaction hash must be 64 hexadecimal characters")
	// ErrInvalidCTID is returned when a tx lookup CTID is not a 16-character hex string with prefix C.
	ErrInvalidCTID = errors.New("tx: ctid must be a 16-character hexadecimal string starting with C")
	// ErrExcessiveTxLedgerRange is returned when max_ledger - min_ledger exceeds 1000.
	ErrExcessiveTxLedgerRange = errors.New("tx: ledger search range cannot exceed 1000 ledgers")
	// ErrConflictingBookAsset is returned when a book asset selector combines mpt_issuance_id
	// with currency or issuer.
	ErrConflictingBookAsset = errors.New("book asset cannot combine mpt_issuance_id with currency or issuer")
	// ErrInvalidBookAsset is returned when a book asset selector has an invalid currency, issuer,
	// or mpt_issuance_id.
	ErrInvalidBookAsset = errors.New("invalid book asset")
	// ErrIdenticalBookAssets is returned when taker_gets and taker_pays refer to the same asset.
	ErrIdenticalBookAssets = errors.New("taker_gets and taker_pays must be distinct assets")
)
