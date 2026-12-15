//revive:disable:var-naming
package types

import (
	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// DelegateFilterType specifies how account_tx filters delegated transactions.
type DelegateFilterType string

const (
	// DelegateFilterActor filters transactions executed by a delegate actor.
	DelegateFilterActor DelegateFilterType = "actor"
	// DelegateFilterAuthorizer filters transactions authorized by a delegating account.
	DelegateFilterAuthorizer DelegateFilterType = "authorizer"
)

// DelegateFilter filters account_tx results by delegation role and optional counterparty.
type DelegateFilter struct {
	DelegateFilter DelegateFilterType `json:"delegate_filter"`
	CounterParty   types.Address      `json:"counter_party,omitempty"`
}

// Validate checks that DelegateFilter has a valid delegate_filter value and,
// when provided, a valid classic address counter_party.
func (d *DelegateFilter) Validate() error {
	if d == nil {
		return nil
	}
	if d.DelegateFilter != DelegateFilterActor && d.DelegateFilter != DelegateFilterAuthorizer {
		return ErrInvalidDelegateFilter
	}
	if d.CounterParty != "" && !addresscodec.IsValidClassicAddress(d.CounterParty.String()) {
		return ErrInvalidDelegateCounterParty
	}
	return nil
}
