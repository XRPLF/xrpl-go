// Package types contains data structures for subscription stream types.
//
//revive:disable:var-naming
package types

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	transactions "github.com/XRPLF/xrpl-go/xrpl/transaction"
)

// ResponseWarning aliases common.ResponseWarning for warnings returned in a stream notification.
type ResponseWarning = common.ResponseWarning

// TransactionStream represents a transaction notification in a subscription stream.
// It decodes both API v2 ("tx_json") and API v1 ("transaction") wire payloads.
type TransactionStream struct {
	// The ledger close time represented in ISO 8601 time format.
	CloseTimeISO string `json:"close_time_iso"`
	// `transaction` indicates this is the notification of a transaction, which could
	// come from several possible streams.
	Type Type `json:"type"`
	// The status of the transaction notification (for example, "closed" or "proposed").
	Status string `json:"status,omitempty"`
	// String Transaction result code
	EngineResult string `json:"engine_result"`
	// Numeric transaction response code, if applicable.
	EngineResultCode int `json:"engine_result_code"`
	// Human-readable explanation for the transaction response.
	EngineResultMessage string `json:"engine_result_message"`
	// The unique has identifier of the transaction.
	Hash common.LedgerHash `json:"hash"`
	// (May be omitted) The Concise Transaction Identifier (CTID) of the transaction.
	CTID string `json:"ctid,omitempty"`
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
	Transaction transactions.FlatTransaction `json:"tx_json"`
	// If true, this transaction is included in a validated ledger and its outcome is final.
	// Responses from the transaction stream should always be validated.
	Validated bool `json:"validated"`
	// (May be omitted) Warnings reported by the server alongside the notification.
	Warnings []ResponseWarning `json:"warnings,omitempty"`
}

// UnmarshalJSON decodes a TransactionStream from either API v2 ("tx_json") or
// API v1 ("transaction", including nested "transaction.hash") wire payloads
// without mutating the receiver on error.
func (t *TransactionStream) UnmarshalJSON(data []byte) error {
	if t == nil {
		return &json.InvalidUnmarshalError{Type: reflect.TypeFor[*TransactionStream]()}
	}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	type Alias TransactionStream
	aux := struct {
		LegacyTransaction transactions.FlatTransaction `json:"transaction"`
		Alias
	}{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	res := TransactionStream(aux.Alias)
	if res.Transaction == nil && aux.LegacyTransaction != nil {
		res.Transaction = aux.LegacyTransaction
	}
	if res.Hash == "" && res.Transaction != nil {
		if hash, ok := res.Transaction["hash"].(string); ok && hash != "" {
			res.Hash = common.LedgerHash(hash)
		}
	}
	*t = res
	return nil
}
