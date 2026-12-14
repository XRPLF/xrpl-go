// Package types contains data structures for subscription stream types.
//
//revive:disable:var-naming
package types

// ServerStatusStream represents a serverStatus message emitted by the server
// subscription stream whenever the server's operating mode or load changes.
type ServerStatusStream struct {
	// The value serverStatus indicates this is from the server stream.
	Type Type `json:"type"`
	// The server's current operating mode (for example, "full" or "proposing").
	ServerStatus string `json:"server_status"`
	// The base fee in drops of XRP as of the current open ledger.
	BaseFee uint64 `json:"base_fee,omitempty"`
	// The denominator for load factor calculations.
	LoadBase uint64 `json:"load_base"`
	// The effective load factor of the server, including fee escalation when active.
	LoadFactor uint64 `json:"load_factor"`
	// The local server load factor before transaction queue escalation.
	LoadFactorServer uint64 `json:"load_factor_server,omitempty"`
	// (May be omitted) The open ledger fee level for transaction queue escalation.
	LoadFactorFeeEscalation uint64 `json:"load_factor_fee_escalation,omitempty"`
	// (May be omitted) The minimum processing fee level for queued transactions.
	LoadFactorFeeQueue uint64 `json:"load_factor_fee_queue,omitempty"`
	// (May be omitted) The reference fee level for transaction queue calculations.
	LoadFactorFeeReference uint64 `json:"load_factor_fee_reference,omitempty"`
}
