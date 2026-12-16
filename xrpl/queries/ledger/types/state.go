//revive:disable:var-naming
package types

import (
	"encoding/json"
	"fmt"
	"maps"

	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
)

// State represents a ledger state entry returned by ledger_data in either
// binary mode (Data + Index) or JSON mode (LedgerObject + LedgerEntryType + Index).
type State struct {
	Data            string                  `json:"data,omitempty"`
	LedgerEntryType ledger.EntryType        `json:",omitempty"`
	LedgerObject    ledger.FlatLedgerObject `json:"-"`
	Index           string                  `json:"index"`
}

// UnmarshalJSON decodes both binary-mode and JSON-mode ledger_data state entries
// in a single pass, rejecting non-string values (including null) for present
// index, lowercase data, or LedgerEntryType fields.
func (s *State) UnmarshalJSON(data []byte) error {
	var raw ledger.FlatLedgerObject
	return queryjson.UnmarshalStruct(data, s, &raw, func() error {
		var decoded State
		if v, ok := raw["index"]; ok {
			idx, ok := v.(string)
			if !ok {
				return fmt.Errorf("%w: index got %T", ErrInvalidStateField, v)
			}
			decoded.Index = idx
		}

		isBinary := false
		if v, ok := raw["data"]; ok {
			binData, ok := v.(string)
			if !ok {
				return fmt.Errorf("%w: data got %T", ErrInvalidStateField, v)
			}
			if binData == "" {
				return fmt.Errorf("%w: data must not be empty", ErrInvalidStateField)
			}
			decoded.Data = binData
			isBinary = true
		}

		if v, ok := raw["LedgerEntryType"]; ok {
			entryType, ok := v.(string)
			if !ok {
				return fmt.Errorf("%w: LedgerEntryType got %T", ErrInvalidStateField, v)
			}
			decoded.LedgerEntryType = ledger.EntryType(entryType)
		}

		if !isBinary && len(raw) > 0 {
			decoded.LedgerObject = raw
		}

		*s = decoded
		return nil
	})
}

// MarshalJSON encodes binary-mode entries with data/index and JSON-mode entries
// as the flat ledger object map, giving precedence to exported Index and LedgerEntryType fields.
func (s State) MarshalJSON() ([]byte, error) {
	if s.Data == "" && len(s.LedgerObject) > 0 {
		out := make(map[string]any, len(s.LedgerObject)+2)
		maps.Copy(out, s.LedgerObject)
		if s.Index != "" {
			out["index"] = s.Index
		}
		if s.LedgerEntryType != "" {
			out["LedgerEntryType"] = string(s.LedgerEntryType)
		}
		return json.Marshal(out)
	}

	type stateAlias State
	return json.Marshal(stateAlias(s))
}
