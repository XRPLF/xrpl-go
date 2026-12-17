//revive:disable:var-naming
package types

import (
	"errors"
	"fmt"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/serdes"
	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
)

const (
	// ArrayEndMarker denotes the end of an STArray serialized sequence.
	ArrayEndMarker = 0xF1
	// ObjectEndMarker denotes the end of an STObject within an STArray.
	ObjectEndMarker = 0xE1

	// arrayEndMarkerName and objectEndMarkerName are the field names of the end markers in the definitions.
	arrayEndMarkerName  = "ArrayEndMarker"
	objectEndMarkerName = "ObjectEndMarker"
)

// STArray represents an array of STObject instances.
type STArray struct {
	definitions *definitions.Definitions
}

func (t *STArray) defs() *definitions.Definitions {
	if t == nil {
		return definitions.Get()
	}
	return resolveDefinitions(t.definitions)
}

// ErrNotSTObjectInSTArray is returned when a non-STObject value is found in an STArray.
var ErrNotSTObjectInSTArray = errors.New("not STObject in STArray. Array fields must be STObjects")

// FromJSON converts a JSON value, which must be a slice of JSON objects, to the
// serialized form of the STArray, including the array end marker.
// It returns an error if the JSON value is not a slice.
func (t *STArray) FromJSON(json any) ([]byte, error) {
	return arrayFromJSON(json, 0, t.defs())
}

func arrayFromJSON(json any, depth int, defs *definitions.Definitions) ([]byte, error) {
	switch v := json.(type) {
	case []any:
		json = v
	case []map[string]any:
		json = make([]any, len(v))
		for i, m := range v {
			json.([]any)[i] = m
		}
	default:
		return nil, ErrNotSTObjectInSTArray
	}

	fieldIDCodec := serdes.NewFieldIDCodec(defs)
	endMarker, err := fieldIDCodec.Encode(arrayEndMarkerName)
	if err != nil {
		return nil, err
	}

	var sink []byte
	for _, v := range json.([]any) {
		st := NewSTObjectWithDefinitions(serdes.NewBinarySerializer(fieldIDCodec), defs)
		b, err := st.fromJSON(v, nil, depth)
		if err != nil {
			return nil, err
		}
		sink = append(sink, b...)
	}
	sink = append(sink, endMarker...)

	return sink, nil
}

// ToJSON reads serialized STObjects from the BinaryParser through the required ArrayEndMarker.
func (t *STArray) ToJSON(p interfaces.BinaryParser, ctx DecodeContext) (any, error) {
	defs := t.defs()
	// Initialize as empty slice (not nil) so empty arrays marshal to [] not null
	value := make([]any, 0)

	for p.HasMore() {
		fi, err := p.ReadField()
		if err != nil {
			return nil, wrapArrayElementErr(ctx.FieldName, len(value), err)
		}

		// Check for ArrayEndMarker FIRST (handles empty arrays)
		if fi.FieldName == arrayEndMarkerName {
			return value, nil
		}
		if fi.FieldName == objectEndMarkerName {
			return nil, wrapArrayElementErr(ctx.FieldName, len(value), fmt.Errorf("%w: %s", ErrUnexpectedEndMarker, fi.FieldName))
		}

		// All array elements must be STObjects
		if fi.Type != "STObject" {
			return nil, wrapArrayElementErr(ctx.FieldName, len(value), ErrNotSTObjectInSTArray)
		}
		if ctx.depth >= MaxNestingDepth {
			return nil, wrapArrayElementErr(ctx.FieldName, len(value), ErrMaxNestingDepth)
		}

		field := DecodeContext{FieldName: fi.FieldName, depth: ctx.depth + 1}
		if fi.IsVLEncoded {
			length, err := p.ReadVariableLength()
			if err != nil {
				return nil, fmt.Errorf("ReadVariableLength error for field %q: %w", fi.FieldName, err)
			}
			field.Length = &length
		}

		res, err := (&STObject{definitions: defs}).ToJSON(p, field)
		if err != nil {
			return nil, wrapArrayElementErr(ctx.FieldName, len(value), err)
		}

		stObj := make(map[string]any)
		stObj[fi.FieldName] = res
		value = append(value, stObj)
	}
	return nil, fmt.Errorf("%w: %s", ErrMissingEndMarker, arrayEndMarkerName)
}

func wrapArrayElementErr(fieldName string, index int, err error) error {
	if fieldName == "" {
		return fmt.Errorf("[%d]: %w", index, err)
	}
	return fmt.Errorf("%s[%d]: %w", fieldName, index, err)
}
