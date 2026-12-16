// Package queryjson provides internal JSON codec helpers shared by XRPL query models.
package queryjson

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
)

// DecodeUseNumber decodes a single JSON value from data into dst with UseNumber
// enabled (preserving json.Number fidelity inside any maps) and rejects trailing tokens.
func DecodeUseNumber(data []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return &json.SyntaxError{Offset: dec.InputOffset()}
		}
		return err
	}
	return nil
}

// UnmarshalStruct guards nil receivers and top-level JSON null before unmarshaling
// data into aux with UseNumber (preserving json.Number fidelity inside any maps)
// and returning the result of commit.
func UnmarshalStruct[T any](data []byte, dst *T, aux any, commit func() error) error {
	if dst == nil {
		return &json.InvalidUnmarshalError{Type: reflect.TypeFor[*T]()}
	}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	if err := DecodeUseNumber(data, aux); err != nil {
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
	if o == nil {
		return &json.InvalidUnmarshalError{Type: reflect.TypeFor[*OptionalLedgerSpecifier]()}
	}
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
	if m == nil {
		return &json.InvalidUnmarshalError{Type: reflect.TypeFor[*MetaField[T]]()}
	}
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
	if err := DecodeUseNumber(trimmed, &obj); err != nil {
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
