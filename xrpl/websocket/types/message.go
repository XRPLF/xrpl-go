// Package types contains data structures for websocket message types.
// revive:disable:var-naming
package types

import (
	"bytes"
	"encoding/json"

	"github.com/XRPLF/xrpl-go/xrpl/queries/subscription/types"
)

// Message is a struct that represents a message from the websocket.
// It contains every field that can be found in a websocket message.
type Message struct {
	// Type field from all streams
	Type types.Type `json:"type"`
	// ID field from all websocket requests
	ID uint64 `json:"id"`
	// Error field from websocket error responses and typeless error frames (for example, slowDown)
	Error string `json:"error,omitempty"`
}

// UnmarshalJSON decodes a websocket message envelope. For path_find stream
// notifications, non-numeric echoed IDs (such as strings) are tolerated without
// failing envelope decoding.
func (m *Message) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var raw struct {
		Type  types.Type      `json:"type"`
		ID    json.RawMessage `json:"id"`
		Error string          `json:"error,omitempty"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	var id uint64
	if trimmed := bytes.TrimSpace(raw.ID); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		if err := json.Unmarshal(trimmed, &id); err != nil && raw.Type != types.PathFindStreamType {
			return err
		}
	}

	*m = Message{
		Type:  raw.Type,
		ID:    id,
		Error: raw.Error,
	}
	return nil
}

// IsRequest returns true if the message has an ID and is neither an error frame
// nor a stream notification that echoes the subscription request ID (such as path_find).
func (m *Message) IsRequest() bool {
	return m.ID != 0 && m.Type != types.PathFindStreamType && !m.IsError()
}

// IsError returns true if the message is a server error frame, either with
// type "error" or with an error code and no type (for example, slowDown).
func (m *Message) IsError() bool {
	return m.Type == "error" || (m.Type == "" && m.Error != "")
}

// IsStream returns true if the message has a non-error stream Type.
func (m *Message) IsStream() bool {
	return m.Type != "" && m.Type != "error"
}
