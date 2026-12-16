// Package types defines WebSocket notifications and order book subscriptions.
// TransactionStream accepts both API v2 and v1 transaction events.
//
//revive:disable:var-naming
package types

// Type represents a subscription stream type for server events.
type Type string

// Stream message types returned by subscription notifications.
const (
	LedgerStreamType      Type = "ledgerClosed"
	ValidationStreamType  Type = "validationReceived"
	TransactionStreamType Type = "transaction"
	PeerStatusStreamType  Type = "peerStatusChange"
	// OrderBookStreamType aliases TransactionStreamType because rippled sends
	// order-book subscription updates as transaction messages.
	OrderBookStreamType    Type = TransactionStreamType
	BookChangesStreamType  Type = "bookChanges"
	ConsensusStreamType    Type = "consensusPhase"
	ManifestStreamType     Type = "manifestReceived"
	PathFindStreamType     Type = "path_find"
	ServerStatusStreamType Type = "serverStatus"
)
