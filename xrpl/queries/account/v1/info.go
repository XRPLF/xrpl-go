package v1

import (
	accounttypes "github.com/XRPLF/xrpl-go/xrpl/queries/account/types"
	typesv1 "github.com/XRPLF/xrpl-go/xrpl/queries/account/v1/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// InfoRequest retrieves information about an account, its activity, and its XRP balance.
// All information is relative to a specific ledger version.
type InfoRequest struct {
	common.BaseRequest
	Account     types.Address          `json:"account"`
	LedgerIndex common.LedgerSpecifier `json:"ledger_index,omitempty"`
	LedgerHash  common.LedgerHash      `json:"ledger_hash,omitempty"`
	Queue       bool                   `json:"queue,omitempty"`
	SignerLists bool                   `json:"signer_lists,omitempty"`
	Strict      bool                   `json:"strict,omitempty"`
}

// Method returns the JSON-RPC method name for InfoRequest.
func (*InfoRequest) Method() string {
	return "account_info"
}

// APIVersion returns the Rippled API version for InfoRequest.
func (*InfoRequest) APIVersion() int {
	return version.RippledAPIV1
}

// Validate returns nil. The client leaves field validation to the server.
func (*InfoRequest) Validate() error {
	return nil
}

// ############################################################################
// Response
// ############################################################################

// InfoResponse contains the account root returned by account_info.
// Check AccountFlags, PseudoAccount and QueueData for nil before reading
// server-specific or optional details.
type InfoResponse struct {
	AccountData        typesv1.AccountData         `json:"account_data"`
	AccountFlags       *accounttypes.AccountFlags  `json:"account_flags,omitempty"`
	PseudoAccount      *accounttypes.PseudoAccount `json:"pseudo_account,omitempty"`
	LedgerCurrentIndex common.LedgerIndex          `json:"ledger_current_index,omitempty"`
	LedgerHash         common.LedgerHash           `json:"ledger_hash,omitempty"`
	LedgerIndex        common.LedgerIndex          `json:"ledger_index,omitempty"`
	QueueData          *accounttypes.QueueData     `json:"queue_data,omitempty"`
	Validated          bool                        `json:"validated"`
}
