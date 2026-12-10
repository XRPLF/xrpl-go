package transaction

import (
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// PathStep represents a single step in a payment path, including optional account, currency, issuer, and MPT issuance ID.
type PathStep struct {
	Account       types.Address `json:"account,omitempty"`
	Currency      string        `json:"currency,omitempty"`
	Issuer        types.Address `json:"issuer,omitempty"`
	MPTIssuanceID string        `json:"mpt_issuance_id,omitempty"`
}

// Flatten returns a map representation of the PathStep.
func (p *PathStep) Flatten() map[string]any {
	flattened := make(map[string]any)

	if p.Account != "" {
		flattened["account"] = p.Account.String()
	}

	if p.Currency != "" {
		flattened["currency"] = p.Currency
	}

	if p.Issuer != "" {
		flattened["issuer"] = p.Issuer.String()
	}

	if p.MPTIssuanceID != "" {
		flattened["mpt_issuance_id"] = p.MPTIssuanceID
	}

	return flattened
}
