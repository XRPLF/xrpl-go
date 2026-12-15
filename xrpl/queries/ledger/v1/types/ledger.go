//revive:disable:var-naming
package types

import (
	"encoding/json"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// BaseLedger represents the core fields of a closed or validated ledger,
// including metadata such as hashes, timestamps, transaction lists, and totals.
type BaseLedger struct {
	AccountHash         string                  `json:"account_hash"`
	AccountState        []any                   `json:"accountState,omitempty"`
	CloseFlags          int                     `json:"close_flags"`
	CloseTime           int                     `json:"close_time"`
	CloseTimeEstimated  bool                    `json:"close_time_estimated,omitempty"`
	CloseTimeHuman      string                  `json:"close_time_human"`
	CloseTimeISO        string                  `json:"close_time_iso,omitempty"`
	CloseTimeResolution int                     `json:"close_time_resolution"`
	Closed              bool                    `json:"closed"`
	LedgerData          string                  `json:"ledger_data,omitempty"`
	LedgerHash          string                  `json:"ledger_hash"`
	LedgerIndex         string                  `json:"ledger_index"`
	ParentCloseTime     int                     `json:"parent_close_time"`
	ParentHash          string                  `json:"parent_hash"`
	TotalCoins          types.XRPCurrencyAmount `json:"total_coins"`
	TransactionHash     string                  `json:"transaction_hash"`
	Transactions        []any                   `json:"transactions,omitempty"`
}

// MarshalJSON encodes binary ledger headers in compact form when LedgerData is set,
// avoiding fabricated zero values for JSON-only header fields. Open-ledger binary
// responses (which omit ledger_data) fall back to standard struct encoding.
func (l BaseLedger) MarshalJSON() ([]byte, error) {
	if l.LedgerData != "" {
		return json.Marshal(struct {
			Closed       bool   `json:"closed"`
			LedgerData   string `json:"ledger_data"`
			AccountState []any  `json:"accountState,omitempty"`
			Transactions []any  `json:"transactions,omitempty"`
		}{
			Closed:       l.Closed,
			LedgerData:   l.LedgerData,
			AccountState: l.AccountState,
			Transactions: l.Transactions,
		})
	}
	type baseLedgerAlias BaseLedger
	return json.Marshal(baseLedgerAlias(l))
}

// QueueData contains information about transactions queued in the ledger,
// including retry counts, preflight and last results, and optional fee details.
type QueueData struct {
	Account            types.Address           `json:"account"`
	Tx                 any                     `json:"tx,omitempty"`
	RetriesRemaining   int                     `json:"retries_remaining"`
	PreflightResult    string                  `json:"preflight_result"`
	LastResult         string                  `json:"last_result,omitempty"`
	AuthChange         bool                    `json:"auth_change,omitempty"`
	Fee                types.XRPCurrencyAmount `json:"fee,omitempty"`
	FeeLevel           types.XRPCurrencyAmount `json:"fee_level,omitempty"`
	MaxSpendDrops      types.XRPCurrencyAmount `json:"max_spend_drops,omitempty"`
	LastLedgerSequence uint32                  `json:"LastLedgerSequence,omitempty"`
}
