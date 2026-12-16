//revive:disable:var-naming
package types

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
)

// ErrNFTHistoryLedgerAndRange is returned when nft_history specifies a point ledger
// selector (ledger_hash or ledger_index) together with a ledger_index_min/ledger_index_max range.
var ErrNFTHistoryLedgerAndRange = fmt.Errorf("nft_history: %w", common.ErrLedgerSelectorAndRange)
