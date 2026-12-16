// Package account defines API v2 requests and responses for accounts, trust lines,
// offers, NFTs and transaction history. Use the v1 subpackage for API v1.
package account

import (
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	accounttypes "github.com/XRPLF/xrpl-go/xrpl/queries/account/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// InfoRequest retrieves information about an account, its activity, and its XRP balance for a specific ledger version.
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

// APIVersion returns the API version supported by InfoRequest.
func (*InfoRequest) APIVersion() int {
	return version.RippledAPIV2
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
	AccountData        ledger.AccountRoot          `json:"account_data"`
	AccountFlags       *accounttypes.AccountFlags  `json:"account_flags,omitempty"`
	PseudoAccount      *accounttypes.PseudoAccount `json:"pseudo_account,omitempty"`
	SignerLists        []ledger.SignerList         `json:"signer_lists,omitzero"`
	LedgerCurrentIndex common.LedgerIndex          `json:"ledger_current_index,omitempty"`
	LedgerHash         common.LedgerHash           `json:"ledger_hash,omitempty"`
	LedgerIndex        common.LedgerIndex          `json:"ledger_index,omitempty"`
	QueueData          *accounttypes.QueueData     `json:"queue_data,omitempty"`
	Validated          bool                        `json:"validated"`
}
