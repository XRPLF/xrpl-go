//revive:disable:var-naming
package account

import (
	accounttypes "github.com/XRPLF/xrpl-go/xrpl/queries/account/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// Transaction represents an account_tx entry. For JSON responses, Tx holds
// tx_json and Meta includes transaction-specific IDs. For binary responses,
// read TxBlob and MetaBlob instead.
type Transaction struct {
	Actor        types.Address                 `json:"actor,omitempty"`
	Authorizer   types.Address                 `json:"authorizer,omitempty"`
	CloseTimeISO string                        `json:"close_time_iso,omitempty"`
	Hash         common.LedgerHash             `json:"hash,omitempty"`
	LedgerHash   common.LedgerHash             `json:"ledger_hash,omitempty"`
	LedgerIndex  uint64                        `json:"ledger_index"`
	Meta         transaction.TxMetadataBuilder `json:"meta,omitzero"`
	MetaBlob     string                        `json:"meta_blob,omitempty"`
	Tx           transaction.FlatTransaction   `json:"tx_json,omitempty"`
	TxBlob       string                        `json:"tx_blob,omitempty"`
	Validated    bool                          `json:"validated"`
}

// UnmarshalJSON resets the receiver before decoding so reusing a Transaction across
// JSON and binary responses never retains stale fields from the previous entry.
func (t *Transaction) UnmarshalJSON(data []byte) error {
	type fields Transaction
	var aux fields
	return queryjson.UnmarshalStruct(data, t, &aux, func() error {
		*t = Transaction(aux)
		return nil
	})
}

// ############################################################################
// Request
// ############################################################################

// TransactionsRequest retrieves one page of account history. Use Delegate
// to filter by actor or authorizer. A non-nil Marker on the response can
// be passed unchanged to request the next page.
// API v2 rejects a point selector combined with range bounds, including -1.
type TransactionsRequest struct {
	common.BaseRequest
	Account        types.Address                `json:"account"`
	Delegate       *accounttypes.DelegateFilter `json:"delegate,omitempty"`
	LedgerIndexMin int                          `json:"ledger_index_min,omitempty"`
	LedgerIndexMax int                          `json:"ledger_index_max,omitempty"`
	LedgerHash     common.LedgerHash            `json:"ledger_hash,omitempty"`
	LedgerIndex    common.LedgerSpecifier       `json:"ledger_index,omitempty"`
	Binary         bool                         `json:"binary,omitempty"`
	Forward        bool                         `json:"forward,omitempty"`
	Limit          int                          `json:"limit,omitempty"`
	Marker         any                          `json:"marker,omitempty"`
}

// Method returns the JSON-RPC method name for TransactionsRequest.
func (*TransactionsRequest) Method() string {
	return "account_tx"
}

// APIVersion returns the API version supported by the request.
func (*TransactionsRequest) APIVersion() int {
	return version.RippledAPIV2
}

// Validate performs stateless validation of the TransactionsRequest, rejecting
// empty accounts, invalid delegate filters, reversed bounds, and v2 point+range conflicts.
func (r *TransactionsRequest) Validate() error {
	return accounttypes.ValidateTransactionsRequest(
		r.Account, r.Delegate, r.LedgerHash, r.LedgerIndex, r.LedgerIndexMin, r.LedgerIndexMax, false,
	)
}

// ############################################################################
// Response
// ############################################################################

// TransactionsResponse represents the expected response from the account_tx method.
type TransactionsResponse struct {
	Account        types.Address      `json:"account"`
	LedgerIndexMin common.LedgerIndex `json:"ledger_index_min"`
	LedgerIndexMax common.LedgerIndex `json:"ledger_index_max"`
	Limit          int                `json:"limit,omitempty"`
	Marker         any                `json:"marker,omitempty"`
	Transactions   []Transaction      `json:"transactions"`
	Validated      bool               `json:"validated"`
}
