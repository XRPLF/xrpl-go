package v1

import (
	"encoding/json"

	accounttypes "github.com/XRPLF/xrpl-go/xrpl/queries/account/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// Transaction represents a transaction with metadata and blob returned by account_tx.
// In v1 binary mode, xrpld returns a hex string in "meta", which is decoded into MetaBlob.
type Transaction struct {
	Actor       types.Address                 `json:"actor,omitempty"`
	Authorizer  types.Address                 `json:"authorizer,omitempty"`
	LedgerIndex uint64                        `json:"ledger_index,omitempty"`
	Meta        transaction.TxMetadataBuilder `json:"meta,omitzero"`
	MetaBlob    string                        `json:"-"`
	Tx          transaction.FlatTransaction   `json:"tx,omitempty"`
	TxBlob      string                        `json:"tx_blob,omitempty"`
	Validated   bool                          `json:"validated"`
}

// UnmarshalJSON decodes both JSON-mode (object "meta") and binary-mode (string "meta") v1 transactions.
func (t *Transaction) UnmarshalJSON(data []byte) error {
	type fields Transaction
	var aux struct {
		fields
		Meta queryjson.MetaField[transaction.TxMetadataBuilder] `json:"meta"`
	}
	return queryjson.UnmarshalStruct(data, t, &aux, func() error {
		decoded := Transaction(aux.fields)
		decoded.Meta = aux.Meta.Object
		decoded.MetaBlob = aux.Meta.Blob
		*t = decoded
		return nil
	})
}

// MarshalJSON encodes Transaction with either a binary string "meta" (when MetaBlob is set)
// or object "meta".
func (t Transaction) MarshalJSON() ([]byte, error) {
	type fields Transaction
	return json.Marshal(struct {
		fields
		Meta queryjson.MetaField[transaction.TxMetadataBuilder] `json:"meta,omitzero"`
	}{
		fields: fields(t),
		Meta:   queryjson.MetaField[transaction.TxMetadataBuilder]{Object: t.Meta, Blob: t.MetaBlob},
	})
}

// ############################################################################
// Request
// ############################################################################

// TransactionsRequest retrieves one page of account history. Use Delegate
// to filter by actor or authorizer. A non-nil Marker on the response can
// be passed unchanged to request the next page.
// API v1 gives a ledger range precedence over a point selector.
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

// APIVersion returns the Rippled API version for TransactionsRequest.
func (*TransactionsRequest) APIVersion() int {
	return version.RippledAPIV1
}

// Validate checks the TransactionsRequest for valid parameters, preserving v1 range precedence.
func (r *TransactionsRequest) Validate() error {
	return accounttypes.ValidateTransactionsRequest(
		r.Account, r.Delegate, r.LedgerHash, r.LedgerIndex, r.LedgerIndexMin, r.LedgerIndexMax, true,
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
