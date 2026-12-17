// Package types contains types for ledger query responses.
//
//revive:disable:var-naming
package types

import (
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// BaseLedger holds ledger header fields and any requested contents.
// AccountState requires Accounts or Full. It contains entry IDs by default
// and expanded objects with Expand or Full. Binary takes precedence and
// returns objects with hash and tx_blob.
// CloseTime and ParentCloseTime are seconds since the Ripple Epoch.
type BaseLedger struct {
	AccountHash         string                  `json:"account_hash"`
	AccountState        []any                   `json:"accountState,omitzero"`
	CloseFlags          int                     `json:"close_flags"`
	CloseTime           int                     `json:"close_time"`
	CloseTimeEstimated  bool                    `json:"close_time_estimated,omitempty"`
	CloseTimeHuman      string                  `json:"close_time_human,omitempty"`
	CloseTimeISO        string                  `json:"close_time_iso,omitempty"`
	CloseTimeResolution int                     `json:"close_time_resolution"`
	Closed              bool                    `json:"closed"`
	LedgerData          string                  `json:"ledger_data,omitempty"`
	LedgerHash          string                  `json:"ledger_hash"`
	LedgerIndex         common.LedgerIndex      `json:"ledger_index"`
	ParentCloseTime     int                     `json:"parent_close_time"`
	ParentHash          string                  `json:"parent_hash"`
	TotalCoins          types.XRPCurrencyAmount `json:"total_coins"`
	TransactionHash     string                  `json:"transaction_hash"`
	Transactions        []any                   `json:"transactions,omitzero"`
}

// LedgerSnapshot wraps a BaseLedger inside the closed or open branch of an
// unspecified ledger response.
type LedgerSnapshot struct {
	Ledger BaseLedger `json:"ledger"`
}

// QueueData describes a transaction in the open ledger's queue.
// Read Hash, TxJSON or TxBlob according to the requested expansion and encoding.
type QueueData struct {
	Account            types.Address               `json:"account"`
	Hash               types.Hash256               `json:"hash,omitempty"`
	TxJSON             transaction.FlatTransaction `json:"tx_json,omitempty"`
	TxBlob             string                      `json:"tx_blob,omitempty"`
	RetriesRemaining   int                         `json:"retries_remaining"`
	PreflightResult    string                      `json:"preflight_result"`
	LastResult         string                      `json:"last_result,omitempty"`
	AuthChange         bool                        `json:"auth_change"`
	Fee                types.XRPCurrencyAmount     `json:"fee,omitempty"`
	FeeLevel           types.XRPCurrencyAmount     `json:"fee_level,omitempty"`
	MaxSpendDrops      types.XRPCurrencyAmount     `json:"max_spend_drops,omitempty"`
	LastLedgerSequence uint32                      `json:"LastLedgerSequence,omitempty"`
	Validated          *bool                       `json:"validated,omitempty"`
	OwnerFunds         string                      `json:"owner_funds,omitempty"`
}
