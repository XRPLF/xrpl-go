//revive:disable:var-naming
package types

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
)

// ErrInvalidFeatureVetoed is returned when a feature's vetoed field is neither a boolean nor a string.
var ErrInvalidFeatureVetoed = errors.New("feature: vetoed must be a boolean or string")

// FeatureVetoed represents xrpld's union "vetoed" field, which may be a boolean
// (true/false) or a string status such as "Obsolete".
type FeatureVetoed struct {
	Bool *bool
	Text string
}

// IsZero reports whether neither Bool nor Text is set, supporting `json:",omitzero"`.
func (v FeatureVetoed) IsZero() bool {
	return v.Bool == nil && v.Text == ""
}

// MarshalJSON encodes Bool when set, otherwise Text (or null if zero).
func (v FeatureVetoed) MarshalJSON() ([]byte, error) {
	if v.Bool != nil {
		return json.Marshal(*v.Bool)
	}
	if v.Text != "" {
		return json.Marshal(v.Text)
	}
	return []byte("null"), nil
}

// UnmarshalJSON decodes either a JSON boolean or JSON string into FeatureVetoed.
func (v *FeatureVetoed) UnmarshalJSON(data []byte) error {
	if v == nil {
		return &json.InvalidUnmarshalError{Type: reflect.TypeFor[*FeatureVetoed]()}
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*v = FeatureVetoed{}
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*v = FeatureVetoed{Text: s}
		return nil
	}
	var b bool
	if err := json.Unmarshal(trimmed, &b); err == nil {
		*v = FeatureVetoed{Bool: &b}
		return nil
	}
	return fmt.Errorf("%w: got %s", ErrInvalidFeatureVetoed, string(trimmed))
}

// FeatureStatus represents the status of a server feature including its enabled state,
// name, support status, and optional administrative voting fields.
type FeatureStatus struct {
	Enabled     bool          `json:"enabled"`
	Majority    uint32        `json:"majority,omitempty"`
	Name        string        `json:"name,omitempty"`
	Supported   bool          `json:"supported"`
	Vetoed      FeatureVetoed `json:"vetoed,omitzero"`
	Count       *uint32       `json:"count,omitempty"`
	Threshold   *uint32       `json:"threshold,omitempty"`
	Validations *uint32       `json:"validations,omitempty"`
}
