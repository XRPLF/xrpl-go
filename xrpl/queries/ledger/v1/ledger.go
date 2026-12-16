// Package v1 contains version 1 ledger queries for XRPL.
package v1

import (
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	ledgertypesv1 "github.com/XRPLF/xrpl-go/xrpl/queries/ledger/v1/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
)

// ############################################################################
// Request
// ############################################################################

// Request is the request type for the ledger method.
// It retrieves information about the public ledger, allowing you to specify
// ledger hash or index and control the returned data (full, accounts, transactions, etc.).
type Request struct {
	common.BaseRequest
	// A 32-byte hex string for the ledger version to use. (See Specifying Ledgers).
	LedgerHash common.LedgerHash `json:"ledger_hash,omitempty"`
	// The ledger index of the ledger to use, or a shortcut string to choose a ledger automatically. (See Specifying Ledgers)
	LedgerIndex common.LedgerSpecifier `json:"ledger_index,omitempty"`
	Full        bool                   `json:"full,omitempty"`
	Accounts    bool                   `json:"accounts,omitempty"`
	// Provide full JSON-formatted information for transaction/account information instead of only hashes. The default is false. Ignored unless you request transactions, accounts, or both.
	Expand bool `json:"expand,omitempty"`
	// If true, return information on transactions in the specified ledger version. The default is false. Ignored if you did not specify a ledger version.
	Transactions bool `json:"transactions,omitempty"`
	// If true, include owner_funds field in the metadata of OfferCreate transactions in the response. The default is false. Ignored unless transactions are included and expand is true.
	OwnerFunds bool `json:"owner_funds,omitempty"`
	// Binary requests hex-encoded data when LedgerHash or LedgerIndex is set.
	// For closed ledgers, LedgerData holds the header. State entries include
	// tx_blob even without Expand. For transaction blobs, set Binary,
	// Transactions and Expand. Without elevated privileges, xrpld returns
	// noPermission for Full or Accounts.
	Binary bool `json:"binary,omitempty"`
	// If true, and the command is requesting the current ledger, includes an array of queued transactions in the results. The default is false.
	Queue bool             `json:"queue,omitempty"`
	Type  ledger.EntryType `json:"type,omitempty"`
}

// Method returns the JSON-RPC method name for the Request.
func (*Request) Method() string {
	return "ledger"
}

// APIVersion returns the API version for the Request.
func (*Request) APIVersion() int {
	return version.RippledAPIV1
}

// Validate returns nil. The client leaves field validation to the server.
func (*Request) Validate() error {
	return nil
}

// ############################################################################
// Response
// ############################################################################

// Response holds a selected Ledger or, on xrpld without a selector,
// separate Closed and Open snapshots. Check the pointers before use.
// A nil Validated means the server omitted the field. Only a non-nil
// pointer to true confirms validation.
type Response struct {
	Ledger             *ledgertypesv1.BaseLedger     `json:"ledger,omitempty"`
	Closed             *ledgertypesv1.LedgerSnapshot `json:"closed,omitempty"`
	Open               *ledgertypesv1.LedgerSnapshot `json:"open,omitempty"`
	LedgerHash         string                        `json:"ledger_hash,omitempty"`
	LedgerIndex        common.LedgerIndex            `json:"ledger_index,omitempty"`
	LedgerCurrentIndex common.LedgerIndex            `json:"ledger_current_index,omitempty"`
	Validated          *bool                         `json:"validated,omitempty"`
	QueueData          []ledgertypesv1.QueueData     `json:"queue_data,omitempty"`
}
