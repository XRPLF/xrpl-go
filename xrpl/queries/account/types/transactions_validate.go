//revive:disable:var-naming
package types

import (
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	txtypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ValidateTransactionsRequest validates the stateless account, delegate, and ledger
// range fields shared by v1 and v2 account_tx requests.
func ValidateTransactionsRequest(
	account txtypes.Address,
	delegate *DelegateFilter,
	ledgerHash common.LedgerHash,
	ledgerIndex common.LedgerSpecifier,
	minIndex, maxIndex int,
	allowPointWithRange bool,
) error {
	if account == "" {
		return ErrNoAccountID
	}
	if err := delegate.Validate(); err != nil {
		return err
	}
	if err := common.ValidateLedgerRange(ledgerHash, ledgerIndex, minIndex, maxIndex, allowPointWithRange); err != nil {
		return err
	}
	// xrpld API v2 rejects any present ledger_index_min/ledger_index_max field
	// alongside ledger_hash/ledger_index before interpreting -1 defaults; non-zero
	// int fields are serialized by omitempty.
	if !allowPointWithRange && (ledgerHash != "" || ledgerIndex != nil) && (minIndex != 0 || maxIndex != 0) {
		return common.ErrLedgerSelectorAndRange
	}
	return nil
}
