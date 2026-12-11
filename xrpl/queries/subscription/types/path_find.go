// Package types contains data structures for subscription stream types.
//
//revive:disable:var-naming
package types

import (
	"encoding/json"

	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	txtypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// PathFindStream represents a path_find stream update sent periodically when
// the best payment paths change across ledgers.
type PathFindStream struct {
	// The value path_find indicates this is a pathfinding update.
	Type Type `json:"type"`
	// Unique address that would send a transaction.
	SourceAccount txtypes.Address `json:"source_account"`
	// Unique address of the account that would receive a transaction.
	DestinationAccount txtypes.Address `json:"destination_account"`
	// Currency amount that the destination would receive in a transaction.
	DestinationAmount any `json:"destination_amount"`
	// (May be omitted) Currency amount that would be spent in the transaction.
	SendMax any `json:"send_max,omitempty"`
	// (May be omitted) Status field when included by a server or proxy on path_find updates.
	Status string `json:"status,omitempty"`
	// (May be omitted) Error code returned when pathfinding fails for an open request.
	Error string `json:"error,omitempty"`
	// (May be omitted) Human-readable error message returned when pathfinding fails.
	ErrorMessage string `json:"error_message,omitempty"`
	// (May be omitted) Raw JSON ID echoed from the WebSocket path_find create
	// request, preserving string and large uint64 (> 2^53) tokens exactly.
	ID json.RawMessage `json:"id,omitempty"`
	// Array of objects with suggested paths to take. If empty, no paths were found.
	Alternatives []pathtypes.Alternative `json:"alternatives"`
	// (May be omitted) Numeric error code returned when pathfinding fails.
	ErrorCode int `json:"error_code,omitempty"`
	// If false, this is the result of an incomplete search. A later reply may have
	// a better path. If true, then this is the best path found.
	FullReply bool `json:"full_reply"`
	// (May be omitted) True when the server closes the pathfinding request.
	Closed bool `json:"closed,omitempty"`
}
