// Package common defines shared client defaults and faucet provider interfaces.
//
//revive:disable var-naming
package common

import "time"

const (
	// LedgerOffset is added to the validated ledger index when autofilling LastLedgerSequence.
	LedgerOffset uint32 = 20

	// DefaultHost is the default host for the XRPL server.
	DefaultHost = "localhost"
	// DefaultMaxRetries is the default bounded retry/polling limit for client operations.
	DefaultMaxRetries = 10
	// DefaultMaxReconnects is the default maximum number of reconnect attempts for websocket.
	DefaultMaxReconnects = 3
	// DefaultFeeCushion is the default fee cushion multiplier.
	DefaultFeeCushion float64 = 1.2
	// DefaultMaxFeeXRP is the default maximum fee in XRP.
	DefaultMaxFeeXRP = "2"

	// DefaultTimeout bounds each HTTP attempt or WebSocket request.
	DefaultTimeout = 5 * time.Second
)
