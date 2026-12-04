package v1

import (
	"github.com/Patel-Raj11/xrpl-go/xrpl/queries/common"
	"github.com/Patel-Raj11/xrpl-go/xrpl/transaction"
)

// ############################################################################
// Request
// ############################################################################

// EntryRequest retrieves information on a single transaction from a specific ledger version.
type EntryRequest struct {
	LedgerHash  common.LedgerHash      `json:"ledger_hash,omitempty"`
	LedgerIndex common.LedgerSpecifier `json:"ledger_index,omitempty"`
	TxHash      string                 `json:"tx_hash"`
}

// Method returns the JSON-RPC method name for EntryRequest.
func (*EntryRequest) Method() string {
	return "transaction_entry"
}

// ############################################################################
// Response
// ############################################################################

// EntryResponse represents the response from the transaction_entry method.
type EntryResponse struct {
	LedgerIndex common.LedgerIndex          `json:"ledger_index"`
	LedgerHash  common.LedgerHash           `json:"ledger_hash,omitempty"`
	Metadata    transaction.TxObjMeta       `json:"metadata"`
	Tx          transaction.FlatTransaction `json:"tx_json"`
}
