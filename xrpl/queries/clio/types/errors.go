//revive:disable:var-naming
package types

import (
	"errors"
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
)

var (
	// ErrInvalidNFTHistoryRequest is returned when an NFTHistoryRequest receiver is nil.
	ErrInvalidNFTHistoryRequest = errors.New("nft_history: request is nil")
	// ErrNFTHistoryLedgerAndRange is returned when nft_history specifies a point ledger
	// selector (ledger_hash or ledger_index) together with a ledger_index_min/ledger_index_max range.
	ErrNFTHistoryLedgerAndRange = fmt.Errorf("nft_history: %w", common.ErrLedgerSelectorAndRange)
	// ErrInvalidNFTsByIssuerRequest is returned when an NFTsByIssuerRequest receiver is nil.
	ErrInvalidNFTsByIssuerRequest = errors.New("nfts_by_issuer: request is nil")
)
