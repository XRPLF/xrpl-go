// Package types contains data structures for subscription stream types.
//
//revive:disable:var-naming
package types

import (
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	txtypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// OrderBook specifies the assets and optional filters for subscribing to an order book stream.
type OrderBook struct {
	TakerGets ledger.Asset    `json:"taker_gets"`
	TakerPays ledger.Asset    `json:"taker_pays"`
	Taker     txtypes.Address `json:"taker,omitempty"`
	Snapshot  bool            `json:"snapshot,omitempty"`
	Both      bool            `json:"both,omitempty"`
	Domain    *string         `json:"domain,omitempty"`
}

// OrderBookStream aliases TransactionStream because rippled sends order-book
// subscription updates with the exact same wire shape as transaction messages.
type OrderBookStream = TransactionStream
