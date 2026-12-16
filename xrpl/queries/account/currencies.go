package account

import (
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// CurrenciesRequest retrieves a list of currencies an account can send or receive based on its trust lines.
type CurrenciesRequest struct {
	common.BaseRequest
	Account     types.Address          `json:"account"`
	LedgerHash  common.LedgerHash      `json:"ledger_hash,omitempty"`
	LedgerIndex common.LedgerSpecifier `json:"ledger_index,omitempty"`
	Strict      bool                   `json:"strict,omitempty"`
	Limit       int                    `json:"limit,omitempty"`
	Marker      any                    `json:"marker,omitempty"`
}

// Method returns the RPC method name for CurrenciesRequest.
func (*CurrenciesRequest) Method() string {
	return "account_currencies"
}

// APIVersion returns the API version for CurrenciesRequest.
func (*CurrenciesRequest) APIVersion() int {
	return version.RippledAPIV2
}

// Validate checks the CurrenciesRequest for correctness.
// TODO: Implement V2
func (*CurrenciesRequest) Validate() error {
	return nil
}

// CurrenciesResponse represents the response returned by the account_currencies method.
type CurrenciesResponse struct {
	LedgerCurrentIndex common.LedgerIndex `json:"ledger_current_index,omitempty"`
	LedgerHash         common.LedgerHash  `json:"ledger_hash,omitempty"`
	LedgerIndex        common.LedgerIndex `json:"ledger_index,omitempty"`
	Limit              int                `json:"limit,omitempty"`
	Marker             any                `json:"marker,omitempty"`
	ReceiveCurrencies  []string           `json:"receive_currencies"`
	SendCurrencies     []string           `json:"send_currencies"`
	Validated          bool               `json:"validated"`
}
