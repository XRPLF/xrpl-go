//revive:disable:var-naming
package types

import "errors"

var (
	// ErrInvalidNFTHistoryRequest is returned when an NFTHistoryRequest receiver is nil.
	ErrInvalidNFTHistoryRequest = errors.New("nft_history: request is nil")
	// ErrNFTHistoryLedgerAndRange is returned when nft_history specifies a point ledger
	// selector (ledger_hash or ledger_index) together with a ledger_index_min/ledger_index_max range.
	ErrNFTHistoryLedgerAndRange = errors.New("nft_history: cannot specify ledger_hash or ledger_index together with ledger_index_min or ledger_index_max")
)
