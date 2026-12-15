// Package queryjson provides internal JSON codec helpers shared by XRPL query models.
package queryjson

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
)

// UnmarshalStruct guards nil receivers and top-level JSON null before unmarshaling
// data into aux and returning the result of commit.
func UnmarshalStruct[T any](data []byte, dst *T, aux any, commit func() error) error {
	if dst == nil {
		return &json.InvalidUnmarshalError{Type: reflect.TypeFor[*T]()}
	}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	return commit()
}

// OptionalLedgerSpecifier decodes an optional JSON ledger_index field (numeric or named)
// via common.UnmarshalLedgerSpecifier.
type OptionalLedgerSpecifier struct {
	Value common.LedgerSpecifier
}

// UnmarshalJSON decodes a numeric or named ledger specifier into Value.
func (o *OptionalLedgerSpecifier) UnmarshalJSON(data []byte) error {
	spec, err := common.UnmarshalLedgerSpecifier(data)
	if err != nil {
		return err
	}
	o.Value = spec
	return nil
}

// MetaField encodes and decodes a v1 JSON "meta" field that may be either a hex
// string (binary mode) or a structured metadata object (JSON mode).
type MetaField[T any] struct {
	Object T
	Blob   string
}

// UnmarshalJSON decodes a string metadata blob into Blob or an object into Object,
// replacing the receiver atomically on success so reusing a MetaField clears the inactive arm.
func (m *MetaField[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var blob string
		if err := json.Unmarshal(trimmed, &blob); err != nil {
			return err
		}
		*m = MetaField[T]{Blob: blob}
		return nil
	}
	var obj T
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return err
	}
	*m = MetaField[T]{Object: obj}
	return nil
}

// MarshalJSON encodes Blob when non-empty, otherwise Object.
func (m MetaField[T]) MarshalJSON() ([]byte, error) {
	if m.Blob != "" {
		return json.Marshal(m.Blob)
	}
	return json.Marshal(m.Object)
}

// IsZero reports whether neither Blob nor Object is populated, supporting `json:",omitzero"`.
func (m MetaField[T]) IsZero() bool {
	return m.Blob == "" && reflect.ValueOf(m.Object).IsZero()
}
