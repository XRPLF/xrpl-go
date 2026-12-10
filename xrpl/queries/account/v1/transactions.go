package v1

import (
	"encoding/json"

	accounttypes "github.com/XRPLF/xrpl-go/xrpl/queries/account/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// Transaction represents a transaction with metadata and blob returned by account_tx.
// In v1 binary mode, xrpld returns a hex string in "meta", which is decoded into MetaBlob.
type Transaction struct {
	LedgerIndex uint64                      `json:"ledger_index,omitempty"`
	Meta        transaction.TxObjMeta       `json:"meta,omitzero"`
	MetaBlob    string                      `json:"-"`
	Tx          transaction.FlatTransaction `json:"tx,omitempty"`
	TxBlob      string                      `json:"tx_blob,omitempty"`
	Validated   bool                        `json:"validated"`
}

// UnmarshalJSON decodes both JSON-mode (object "meta") and binary-mode (string "meta") v1 transactions.
func (t *Transaction) UnmarshalJSON(data []byte) error {
	type transactionAlias Transaction
	var aux struct {
		transactionAlias
		Meta json.RawMessage `json:"meta"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	decoded := Transaction(aux.transactionAlias)
	if err := common.UnmarshalMetaOrBlob(aux.Meta, &decoded.Meta, &decoded.MetaBlob); err != nil {
		return err
	}

	*t = decoded
	return nil
}

// MarshalJSON encodes Transaction with either a binary string "meta" (when MetaBlob is set)
// or object "meta".
func (t Transaction) MarshalJSON() ([]byte, error) {
	type transactionAlias Transaction
	if t.MetaBlob != "" {
		return json.Marshal(struct {
			transactionAlias
			Meta string `json:"meta"`
		}{
			transactionAlias: transactionAlias(t),
			Meta:             t.MetaBlob,
		})
	}
	return json.Marshal(transactionAlias(t))
}

// ############################################################################
// Request
// ############################################################################

// TransactionsRequest retrieves a list of transactions involving the specified account.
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

// Validate checks the TransactionsRequest for valid parameters.
func (r *TransactionsRequest) Validate() error {
	return r.Delegate.Validate()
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
