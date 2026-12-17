// Package types defines API v1 WebSocket subscription data and notifications.
//
//revive:disable:var-naming
package types

// Type represents a v1 subscription stream type.
type Type string

// Stream types used in v1 subscription requests.
const (
	LedgerStreamType      Type = "ledgerClosed"
	ValidationStreamType  Type = "validationReceived"
	TransactionStreamType Type = "transaction"
	PeerStatusStreamType  Type = "peerStatusChange"
	OrderBookStreamType   Type = TransactionStreamType
	ConsensusStreamType   Type = "consensusPhase"
)
