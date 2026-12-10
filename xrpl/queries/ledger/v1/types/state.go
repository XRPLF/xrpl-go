//revive:disable:var-naming
package types

import (
	"encoding/json"
	"maps"

	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
)

// State represents a state object returned by the ledger v1 query in either
// binary mode (Data + Index) or JSON mode (LedgerObject + LedgerEntryType + Index).
type State struct {
	Data            string                  `json:"data,omitempty"`
	LedgerEntryType ledger.EntryType        `json:",omitempty"`
	LedgerObject    ledger.FlatLedgerObject `json:"-"`
	Index           string                  `json:"index"`
}

// UnmarshalJSON decodes both binary-mode and JSON-mode ledger_data state entries.
func (s *State) UnmarshalJSON(data []byte) error {
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	var decoded State
	if idx, ok := raw["index"].(string); ok {
		decoded.Index = idx
	}
	if binData, ok := raw["data"].(string); ok {
		decoded.Data = binData
	}
	if entryType, ok := raw["LedgerEntryType"].(string); ok {
		decoded.LedgerEntryType = ledger.EntryType(entryType)
	}
	if decoded.Data == "" && len(raw) > 0 {
		decoded.LedgerObject = ledger.FlatLedgerObject(raw)
	}

	*s = decoded
	return nil
}

// MarshalJSON encodes binary-mode entries with data/index and JSON-mode entries
// as the flat ledger object map.
func (s State) MarshalJSON() ([]byte, error) {
	if s.Data == "" && len(s.LedgerObject) > 0 {
		out := make(map[string]any, len(s.LedgerObject)+2)
		maps.Copy(out, s.LedgerObject)
		if s.Index != "" {
			if _, ok := out["index"]; !ok {
				out["index"] = s.Index
			}
		}
		if s.LedgerEntryType != "" {
			if _, ok := out["LedgerEntryType"]; !ok {
				out["LedgerEntryType"] = string(s.LedgerEntryType)
			}
		}
		return json.Marshal(out)
	}

	type stateAlias State
	return json.Marshal(stateAlias(s))
}
