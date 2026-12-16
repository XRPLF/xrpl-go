//revive:disable:var-naming
package types

import (
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	transactions "github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// OrderBook represents an order book subscription configuration for tracking asset exchanges.
type OrderBook struct {
	TakerGets ledger.Asset  `json:"taker_gets"`
	TakerPays ledger.Asset  `json:"taker_pays"`
	Taker     types.Address `json:"taker,omitempty"`
	Snapshot  bool          `json:"snapshot,omitempty"`
	Both      bool          `json:"both,omitempty"`
	Domain    *string       `json:"domain,omitempty"`
}

// OrderBookStream documented as identical to TransactionStream
type OrderBookStream struct {
	// `transaction` indicates this is the notification of a transaction, which could
	// come from several possible streams.
	Type Type `json:"type"`
	// String Transaction result code
	EngineResult string `json:"engine_result"`
	// Numeric transaction response code, if applicable.
	EngineResultCode int `json:"engine_result_code"`
	// Human-readable explanation for the transaction response.
	EngineResultMessage string `json:"engine_result_message"`
	// (Unvalidated transactions only) The ledger index of the current in-progress ledger
	// version for which this transaction is currently proposed.
	LedgerCurrentIndex common.LedgerIndex `json:"ledger_current_index,omitempty"`
	// (Validated transactions only) The identifying hash of the ledger version that includes
	// this transaction
	LedgerHash common.LedgerHash `json:"ledger_hash,omitempty"`
	// (Validated transactions only) The ledger index of the ledger version that includes
	// this transaction.
	LedgerIndex common.LedgerIndex `json:"ledger_index,omitempty"`
	// (Validated transactions only) The transaction metadata, which shows the exact outcome
	// of the transaction in detail.
	Meta transactions.TxMetadataBuilder `json:"meta,omitzero"`
	// The definition of the transaction in JSON format.
	Transaction transactions.FlatTransaction `json:"transaction"`
	// If true, this transaction is included in a validated ledger and its outcome is final.
	// Responses from the transaction stream should always be validated.
	Validated bool `json:"validated"`
}
