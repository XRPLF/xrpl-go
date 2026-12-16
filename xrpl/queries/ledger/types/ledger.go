// Package types contains types for ledger query responses.
//
//revive:disable:var-naming
package types

import (
	"encoding/json"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// BaseLedger represents the basic ledger data returned by ledger requests.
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

// MarshalJSON encodes the four header shapes emitted by xrpld's LedgerToJson:
// closed binary (ledger_data set), open binary (closed:false only), open non-full JSON
// (closed:false + ledger_index + parent_hash), and full JSON (omitting closed when open).
func (l BaseLedger) MarshalJSON() ([]byte, error) {
	if l.LedgerData != "" {
		return json.Marshal(struct {
			Closed       bool   `json:"closed"`
			LedgerData   string `json:"ledger_data"`
			AccountState []any  `json:"accountState,omitzero"`
			Transactions []any  `json:"transactions,omitzero"`
		}{
			Closed:       l.Closed,
			LedgerData:   l.LedgerData,
			AccountState: l.AccountState,
			Transactions: l.Transactions,
		})
	}
	hasFullHeader := l.LedgerHash != "" || l.AccountHash != "" || l.TransactionHash != ""
	if !l.Closed && !hasFullHeader {
		if l.ParentHash == "" {
			return json.Marshal(struct {
				Closed       bool  `json:"closed"`
				AccountState []any `json:"accountState,omitzero"`
				Transactions []any `json:"transactions,omitzero"`
			}{
				Closed:       false,
				AccountState: l.AccountState,
				Transactions: l.Transactions,
			})
		}
		return json.Marshal(struct {
			Closed       bool               `json:"closed"`
			LedgerIndex  common.LedgerIndex `json:"ledger_index"`
			ParentHash   string             `json:"parent_hash"`
			AccountState []any              `json:"accountState,omitzero"`
			Transactions []any              `json:"transactions,omitzero"`
		}{
			Closed:       false,
			LedgerIndex:  l.LedgerIndex,
			ParentHash:   l.ParentHash,
			AccountState: l.AccountState,
			Transactions: l.Transactions,
		})
	}
	if !l.Closed {
		return json.Marshal(struct {
			AccountHash         string                  `json:"account_hash"`
			AccountState        []any                   `json:"accountState,omitzero"`
			CloseFlags          int                     `json:"close_flags"`
			CloseTime           int                     `json:"close_time"`
			CloseTimeEstimated  bool                    `json:"close_time_estimated,omitempty"`
			CloseTimeHuman      string                  `json:"close_time_human,omitempty"`
			CloseTimeISO        string                  `json:"close_time_iso,omitempty"`
			CloseTimeResolution int                     `json:"close_time_resolution"`
			LedgerHash          string                  `json:"ledger_hash"`
			LedgerIndex         common.LedgerIndex      `json:"ledger_index"`
			ParentCloseTime     int                     `json:"parent_close_time"`
			ParentHash          string                  `json:"parent_hash"`
			TotalCoins          types.XRPCurrencyAmount `json:"total_coins"`
			TransactionHash     string                  `json:"transaction_hash"`
			Transactions        []any                   `json:"transactions,omitzero"`
		}{
			AccountHash:         l.AccountHash,
			AccountState:        l.AccountState,
			CloseFlags:          l.CloseFlags,
			CloseTime:           l.CloseTime,
			CloseTimeEstimated:  l.CloseTimeEstimated,
			CloseTimeHuman:      l.CloseTimeHuman,
			CloseTimeISO:        l.CloseTimeISO,
			CloseTimeResolution: l.CloseTimeResolution,
			LedgerHash:          l.LedgerHash,
			LedgerIndex:         l.LedgerIndex,
			ParentCloseTime:     l.ParentCloseTime,
			ParentHash:          l.ParentHash,
			TotalCoins:          l.TotalCoins,
			TransactionHash:     l.TransactionHash,
			Transactions:        l.Transactions,
		})
	}
	type baseLedgerAlias BaseLedger
	return json.Marshal(baseLedgerAlias(l))
}

// QueueData represents queued transaction details in ledger queue information.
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
