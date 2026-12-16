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

// EntryRequest is the request type for the transaction_entry command.
// It retrieves information on a single transaction from a specific ledger version.
type EntryRequest struct {
	common.BaseRequest
	LedgerHash  common.LedgerHash      `json:"ledger_hash,omitempty"`
	LedgerIndex common.LedgerSpecifier `json:"ledger_index,omitempty"`
	TxHash      string                 `json:"tx_hash"`
}

// Method returns the JSON-RPC method name for the EntryRequest.
func (*EntryRequest) Method() string {
	return "transaction_entry"
}

// APIVersion returns the API version for the EntryRequest.
func (*EntryRequest) APIVersion() int {
	return version.RippledAPIV2
}

// Validate verifies the EntryRequest parameters, returning ErrNoTxHash if r is nil or TxHash is empty.
func (r *EntryRequest) Validate() error {
	if r == nil || r.TxHash == "" {
		return ErrNoTxHash
	}
	return nil
}

// UnmarshalJSON decodes EntryRequest, supporting numeric and named ledger_index specifiers.
func (r *EntryRequest) UnmarshalJSON(data []byte) error {
	type fields EntryRequest
	var aux struct {
		fields
		LedgerIndex queryjson.OptionalLedgerSpecifier `json:"ledger_index"`
	}
	return queryjson.UnmarshalStruct(data, r, &aux, func() error {
		decoded := EntryRequest(aux.fields)
		decoded.LedgerIndex = aux.LedgerIndex.Value
		*r = decoded
		return nil
	})
}

// ############################################################################
// Response
// ############################################################################

// EntryResponse is the response type returned by the transaction_entry command.
// It contains the ledger index, ledger hash, transaction metadata, and the transaction itself.
type EntryResponse struct {
	LedgerIndex  common.LedgerIndex            `json:"ledger_index"`
	LedgerHash   common.LedgerHash             `json:"ledger_hash,omitempty"`
	Meta         transaction.TxMetadataBuilder `json:"meta,omitzero"`
	Tx           transaction.FlatTransaction   `json:"tx_json"`
	Hash         types.Hash256                 `json:"hash,omitempty"`
	CloseTimeISO string                        `json:"close_time_iso,omitempty"`
	Validated    bool                          `json:"validated"`
}
