package transactions

import (
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// TxRequest looks up one transaction. Set either Transaction to a hash
// or CTID to a 16-digit hexadecimal compact transaction ID starting with C.
// When both ledger bounds are nonzero, MaxLedger must be at least MinLedger
// and at most 1000 greater. Set Binary to request hex blobs.
type TxRequest struct {
	common.BaseRequest
	Transaction string             `json:"transaction,omitempty"`
	CTID        string             `json:"ctid,omitempty"`
	Binary      bool               `json:"binary,omitempty"`
	MinLedger   common.LedgerIndex `json:"min_ledger,omitempty"`
	MaxLedger   common.LedgerIndex `json:"max_ledger,omitempty"`
}

// Method returns the JSON-RPC method name for the TxRequest.
func (*TxRequest) Method() string {
	return "tx"
}

// APIVersion returns the API version for the TxRequest.
func (*TxRequest) APIVersion() int {
	return version.RippledAPIV2
}

// Validate verifies that exactly one valid Transaction hash or CTID is specified
// and that any bounded min_ledger/max_ledger range is valid.
func (r *TxRequest) Validate() error {
	if r == nil {
		return ErrInvalidTxRequest
	}
	return common.ValidateTxLookup(r.Transaction, r.CTID, r.MinLedger, r.MaxLedger, ErrInvalidTxRequest)
}

// ############################################################################
// Response
// ############################################################################

// TxResponse holds an API v2 tx result. For JSON read TxJSON and Meta.
// For binary read TxBlob and MetaBlob. A validated transaction can still
// have failed. Check Meta.TransactionResult on the validated JSON response.
//
// When a bounded lookup fails with txnNotFound, xrpld returns searched_all
// on the error response.
type TxResponse struct {
	Date         uint                          `json:"date,omitempty"`
	Hash         types.Hash256                 `json:"hash"`
	LedgerIndex  common.LedgerIndex            `json:"ledger_index,omitempty"`
	LedgerHash   common.LedgerHash             `json:"ledger_hash,omitempty"`
	CloseTimeISO string                        `json:"close_time_iso,omitempty"`
	CTID         string                        `json:"ctid,omitempty"`
	Meta         transaction.TxMetadataBuilder `json:"meta,omitzero"`
	MetaBlob     string                        `json:"meta_blob,omitempty"`
	Validated    bool                          `json:"validated"`
	TxJSON       transaction.FlatTransaction   `json:"tx_json,omitempty"`
	TxBlob       string                        `json:"tx_blob,omitempty"`
}

// UnmarshalJSON resets the receiver before decoding so reusing a TxResponse across
// JSON and binary responses never retains stale fields from the previous transaction.
func (r *TxResponse) UnmarshalJSON(data []byte) error {
	type fields TxResponse
	var aux fields
	return queryjson.UnmarshalStruct(data, r, &aux, func() error {
		*r = TxResponse(aux)
		return nil
	})
}
