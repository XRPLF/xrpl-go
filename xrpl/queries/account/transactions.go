//revive:disable:var-naming
package account

import (
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/common"
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/version"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction/types"
)

// Transaction represents a transaction entry in an account transactions response.
type Transaction struct {
	CloseTimeISO string                      `json:"close_time_iso"`
	Hash         common.LedgerHash           `json:"hash"`
	LedgerHash   common.LedgerHash           `json:"ledger_hash"`
	LedgerIndex  uint64                      `json:"ledger_index"`
	Meta         transaction.TxObjMeta       `json:"meta"`
	Tx           transaction.FlatTransaction `json:"tx_json"`
	TxBlob       string                      `json:"tx_blob"`
	Validated    bool                        `json:"validated"`
}

// ############################################################################
// Request
// ############################################################################

// TransactionsRequest retrieves a list of transactions that involved the specified account.
type TransactionsRequest struct {
	common.BaseRequest
	Account        types.Address          `json:"account"`
	LedgerIndexMin int                    `json:"ledger_index_min,omitempty"`
	LedgerIndexMax int                    `json:"ledger_index_max,omitempty"`
	LedgerHash     common.LedgerHash      `json:"ledger_hash,omitempty"`
	LedgerIndex    common.LedgerSpecifier `json:"ledger_index,omitempty"`
	Binary         bool                   `json:"binary,omitempty"`
	Forward        bool                   `json:"forward,omitempty"`
	Limit          int                    `json:"limit,omitempty"`
	Marker         any                    `json:"marker,omitempty"`
}

// Method returns the JSON-RPC method name for TransactionsRequest.
func (*TransactionsRequest) Method() string {
	return "account_tx"
}

// APIVersion returns the API version supported by the request.
func (*TransactionsRequest) APIVersion() int {
	return version.RippledAPIV2
}

// Validate performs validation of the TransactionsRequest.
// TODO: implement V2
func (*TransactionsRequest) Validate() error {
	return nil
}

// ############################################################################
// Response
// ############################################################################

// TransactionsResponse represents the expected response from the account_tx method.
type TransactionsResponse struct {
	Account        types.Address      `json:"account"`
	LedgerIndexMin common.LedgerIndex `json:"ledger_index_min"`
	LedgerIndexMax common.LedgerIndex `json:"ledger_index_max"`
	Limit          int                `json:"limit"`
	Marker         any                `json:"marker,omitempty"`
	Transactions   []Transaction      `json:"transactions"`
	Validated      bool               `json:"validated"`
}
