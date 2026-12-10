package transactions

import (
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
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

// Validate verifies the EntryRequest parameters, returning ErrNoTxHash if TxHash is empty.
func (r *EntryRequest) Validate() error {
	if r.TxHash == "" {
		return ErrNoTxHash
	}
	return nil
}

// ############################################################################
// Response
// ############################################################################

// EntryResponse is the response type returned by the transaction_entry command.
// It contains the ledger index, ledger hash, transaction metadata, and the transaction itself.
type EntryResponse struct {
	LedgerIndex  common.LedgerIndex          `json:"ledger_index"`
	LedgerHash   common.LedgerHash           `json:"ledger_hash,omitempty"`
	Meta         transaction.TxObjMeta       `json:"meta,omitzero"`
	Metadata     transaction.TxObjMeta       `json:"metadata,omitzero"`
	Tx           transaction.FlatTransaction `json:"tx_json"`
	Hash         types.Hash256               `json:"hash,omitempty"`
	CloseTimeISO string                      `json:"close_time_iso,omitempty"`
	Validated    bool                        `json:"validated,omitempty"`
}
