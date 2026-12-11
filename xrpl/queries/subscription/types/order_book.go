// Package types contains data structures for subscription stream types.
//
//revive:disable:var-naming
package types

import (
	txtypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// OrderBook specifies the currencies and optional filters for subscribing to an order book stream.
type OrderBook struct {
	TakerGets txtypes.IssuedCurrencyAmount `json:"taker_gets"`
	TakerPays txtypes.IssuedCurrencyAmount `json:"taker_pays"`
	Taker     txtypes.Address              `json:"taker"`
	Snapshot  bool                         `json:"snapshot,omitempty"`
	Both      bool                         `json:"both,omitempty"`
	Domain    *string                      `json:"domain,omitempty"`
}

// OrderBookStream aliases TransactionStream because rippled sends order-book
// subscription updates with the exact same wire shape as transaction messages.
type OrderBookStream = TransactionStream
