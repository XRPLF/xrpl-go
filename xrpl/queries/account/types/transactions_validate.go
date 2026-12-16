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
	return common.ValidateLedgerRange(ledgerHash, ledgerIndex, minIndex, maxIndex, allowPointWithRange)
}
