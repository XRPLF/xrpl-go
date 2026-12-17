//revive:disable:var-naming
package types

import (
	"errors"
	"fmt"
	"sort"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/serdes"
	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
)

// MaxNestingDepth is the maximum STObject/STArray nesting depth accepted during encoding and
// decoding, matching xrpld.
const MaxNestingDepth = 10

// STObject represents a map of serialized field instances, where each key is a field name
// and the associated value is the field's value. This structure allows us to represent nested
// and complex structures of the Ripple protocol.
type STObject struct {
	binarySerializer interfaces.BinarySerializer
	definitions      *definitions.Definitions
}

func (t *STObject) defs() *definitions.Definitions {
	if t == nil {
		return definitions.Get()
	}
	return resolveDefinitions(t.definitions)
}

// RawFieldValueOverrides maps field names to their serialized value bytes.
// STObject still writes each field header and variable-length prefix in canonical field order.
type RawFieldValueOverrides map[string][]byte

// NewSTObject returns a new STObject with the given binary serializer.
func NewSTObject(bs interfaces.BinarySerializer) *STObject {
	return &STObject{binarySerializer: bs}
}

// NewSTObjectWithDefinitions returns a new STObject with the given binary serializer and definitions.
// When defs is nil, it uses the default singleton definitions.
func NewSTObjectWithDefinitions(bs interfaces.BinarySerializer, defs *definitions.Definitions) *STObject {
	return &STObject{binarySerializer: bs, definitions: defs}
}

// FromJSON converts a JSON object into a serialized byte slice.
// It works by converting the JSON object into a map of field instances (which include the field definition
// and value), and then serializing each field instance.
// This method returns an error if the JSON input is not a valid object.
func (t *STObject) FromJSON(json any) ([]byte, error) {
	return t.fromJSON(json, nil, 0)
}

// FromJSONWithRawFieldValueOverrides converts a JSON object into a serialized byte slice and
// replaces the value bytes of fields in the current object with the supplied raw values.
func (t *STObject) FromJSONWithRawFieldValueOverrides(
	json any,
	overrides RawFieldValueOverrides,
) ([]byte, error) {
	return t.fromJSON(json, overrides, 0)
}

func (t *STObject) fromJSON(json any, overrides RawFieldValueOverrides, depth int) ([]byte, error) {
	object, ok := json.(map[string]any)
	if !ok {
		return nil, errNotValidJSON
	}
	defs := t.defs()
	fimap, err := createFieldInstanceMapFromJson(object, defs)
	if err != nil {
		return nil, err
	}

	sk := getSortedKeys(fimap)

	for _, v := range sk {
		if !v.IsSerialized {
			continue
		}
		if depth >= MaxNestingDepth {
			return nil, ErrMaxNestingDepth
		}

		b, overridden := overrides[v.FieldName]
		if !overridden {
			b, err = encodeFieldValue(v, fimap[v], depth+1, defs)
			if err != nil {
				return nil, err
			}
		}
		err = t.binarySerializer.WriteFieldAndValue(v, b)
		if err != nil {
			return nil, err
		}
	}
	return t.binarySerializer.GetSink(), nil
}

// fieldAwareEncoder is implemented by types whose JSON encoding depends on the field name.
type fieldAwareEncoder interface {
	fromJSONForField(value any, fieldName string) ([]byte, error)
}

// encodeFieldValue applies field-specific JSON rules and returns value bytes.
// It does not apply raw overrides or write field headers or length prefixes.
func encodeFieldValue(fi definitions.FieldInstance, value any, depth int, defs *definitions.Definitions) ([]byte, error) {
	st := GetSerializedTypeWithDefinitions(fi.Type, defs)
	if st == nil {
		return nil, fmt.Errorf("%w: type %q, field %q", errUnknownFieldType, fi.Type, fi.FieldName)
	}
	switch nested := st.(type) {
	case *STObject:
		return nested.fromJSON(value, nil, depth)
	case *STArray:
		return arrayFromJSON(value, depth, defs)
	}

	if encoder, ok := st.(fieldAwareEncoder); ok {
		return encoder.fromJSONForField(value, fi.FieldName)
	}
	return st.FromJSON(value)
}

// ToJSON reads fields to the end of the input for a root object. Nested objects require ObjectEndMarker.
// When ctx.Length is set (for variable-length STObject fields in custom definitions),
// it enforces the declared byte boundary for the inner fields and requires
// ObjectEndMarker immediately following that payload.
func (t *STObject) ToJSON(p interfaces.BinaryParser, ctx DecodeContext) (any, error) {
	defs := t.defs()
	if ctx.Length != nil {
		if *ctx.Length < 0 {
			return nil, fmt.Errorf("%w: negative length %d", errInvalidVLEncodedSTObject, *ctx.Length)
		}
		content, err := p.ReadBytes(*ctx.Length)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errInvalidVLEncodedSTObject, err)
		}
		sub := serdes.NewBinaryParser(content, defs)
		m, err := t.decodeFields(sub, defs, ctx.depth, true)
		if err != nil {
			return nil, err
		}
		endField, err := p.ReadField()
		if err != nil {
			if errors.Is(err, serdes.ErrParserOutOfBound) {
				return nil, fmt.Errorf("%w: %w: %s: %w", errInvalidVLEncodedSTObject, ErrMissingEndMarker, objectEndMarkerName, err)
			}
			return nil, fmt.Errorf("%w: missing %s: %w", errInvalidVLEncodedSTObject, objectEndMarkerName, err)
		}
		if endField.FieldName != objectEndMarkerName {
			return nil, fmt.Errorf("%w: expected %s, got %q", errInvalidVLEncodedSTObject, objectEndMarkerName, endField.FieldName)
		}
		return m, nil
	}
	return t.decodeFields(p, defs, ctx.depth, false)
}

func (t *STObject) decodeFields(
	p interfaces.BinaryParser,
	defs *definitions.Definitions,
	depth int,
	forbidEndMarker bool,
) (map[string]any, error) {
	m := make(map[string]any)
	// A nested object closes with ObjectEndMarker. A root object and a length-prefixed payload
	// close at the end of the input.
	endsWithMarker := depth > 0 && !forbidEndMarker

	for p.HasMore() {
		fi, err := p.ReadField()
		if err != nil {
			return nil, fmt.Errorf("ReadField error: %w", err)
		}

		if fi.FieldName == objectEndMarkerName && endsWithMarker {
			return m, nil
		}
		if fi.FieldName == objectEndMarkerName || fi.FieldName == arrayEndMarkerName {
			if forbidEndMarker {
				return nil, fmt.Errorf("%w: unexpected %s inside payload", errInvalidVLEncodedSTObject, fi.FieldName)
			}
			return nil, fmt.Errorf("%w: %s", ErrUnexpectedEndMarker, fi.FieldName)
		}
		if depth >= MaxNestingDepth {
			return nil, ErrMaxNestingDepth
		}

		var st SerializedType
		if fi.Type == "STObject" {
			st = &STObject{definitions: defs}
		} else {
			st = GetSerializedTypeWithDefinitions(fi.Type, defs)
		}
		if st == nil {
			return nil, fmt.Errorf("%w: type %q, field %q", errUnknownFieldType, fi.Type, fi.FieldName)
		}

		field := DecodeContext{FieldName: fi.FieldName, depth: depth + 1}
		if fi.IsVLEncoded {
			length, err := p.ReadVariableLength()
			if err != nil {
				return nil, fmt.Errorf("ReadVariableLength error for field %q: %w", fi.FieldName, err)
			}
			field.Length = &length
		}
		res, err := st.ToJSON(p, field)
		if err != nil {
			if field.Length != nil {
				return nil, fmt.Errorf("ToJSON error for VL field %q (type=%s, vlen=%d): %w", fi.FieldName, fi.Type, *field.Length, err)
			}
			return nil, fmt.Errorf("ToJSON error for field %q (type=%s): %w", fi.FieldName, fi.Type, err)
		}

		res, err = enumToStr(fi, res, defs)
		if err != nil {
			return nil, err
		}

		if _, exists := m[fi.FieldName]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateField, fi.FieldName)
		}
		m[fi.FieldName] = res
	}
	if endsWithMarker {
		return nil, fmt.Errorf("%w: %s", ErrMissingEndMarker, objectEndMarkerName)
	}
	return m, nil
}

// nolint
// createFieldInstanceMapFromJson creates a map of field instances from a JSON object.
// Each key-value pair in the JSON object is converted into a field instance, where the key
// represents the field name and the value is the field's value.
// Special handling for PermissionValue fields: converts string permission names to numeric values.
// Also handles X-addresses by extracting embedded tags.
//
//lint:ignore U1000 // ignore this for now
func createFieldInstanceMapFromJson(json map[string]any, defs *definitions.Definitions) (map[definitions.FieldInstance]any, error) {
	// First pass: copy fields and handle X-addresses.
	processedJSON := make(map[string]any, len(json))
	for k, v := range json {
		processedJSON[k] = v
	}

	// Process X-addresses without mutating the map being ranged over.
	for k, v := range json {
		strVal, ok := v.(string)
		if !ok {
			continue
		}

		if !addresscodec.IsValidXAddress(strVal) {
			continue
		}

		// Decode X-address
		classicAddr, tag, hasTag, _, err := addresscodec.XAddressToClassicAddress(strVal)
		if err != nil {
			return nil, fmt.Errorf("failed to decode X-address for field %s: %w", k, err)
		}

		// Replace X-address with classic address
		processedJSON[k] = classicAddr

		// If there's an embedded tag, add it as SourceTag or DestinationTag
		if hasTag {
			var tagFieldName string
			switch k {
			case "Destination":
				tagFieldName = "DestinationTag"
			case "Account":
				tagFieldName = "SourceTag"
			default:
				return nil, fmt.Errorf("%w: %s", ErrAccountIDTagNotAllowed, k)
			}

			if existing, exists := processedJSON[tagFieldName]; exists {
				return nil, fmt.Errorf("%w: %s X-address has embedded tag %d but %s=%v is also set", ErrDuplicateXAddressTag, k, tag, tagFieldName, existing)
			}
			processedJSON[tagFieldName] = tag
		}
	}

	// Second pass: create field instance map
	m := make(map[definitions.FieldInstance]any, len(processedJSON))

	for k, v := range processedJSON {
		fi, err := defs.GetFieldInstanceByFieldName(k)
		if err != nil {
			return nil, err
		}

		v, err = parseSpecialFields(k, v, defs)
		if err != nil {
			return nil, err
		}

		m[*fi] = v
	}
	return m, nil
}

// parseSpecialFields is a helper function that handles special fields that need type parsing.
func parseSpecialFields(k string, v any, defs *definitions.Definitions) (any, error) {
	if k == "PermissionValue" {
		if strValue, ok := v.(string); ok {
			permissionValue, err := defs.GetDelegatablePermissionValueByName(strValue)
			if err != nil {
				return nil, err
			}
			//nolint:gosec // G115: integer overflow conversion int -> uint32, value is bounded by protocol
			return uint32(permissionValue), nil
		}
	}

	return v, nil
}

// nolint
//
// getSortedKeys is a helper function to sort the keys of a map of field instances based on
// their ordinal values. This is used to ensure that the fields are serialized in the
// correct order.
//
//lint:ignore U1000 // ignore this for now
func getSortedKeys(m map[definitions.FieldInstance]any) []definitions.FieldInstance {
	keys := make([]definitions.FieldInstance, 0, len(m))

	for k := range m {
		keys = append(keys, k)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return keys[i].Ordinal < keys[j].Ordinal
	})
	return keys
}

// enumToStr is a helper function that takes a field instance and its associated value,
// and returns a string representation of the value if the field is an enumerated type
// (i.e., TransactionType, TransactionResult, LedgerEntryType, PermissionValue).
// If the field is not an enumerated type, the original value is returned.
func enumToStr(fi *definitions.FieldInstance, value any, defs *definitions.Definitions) (any, error) {
	switch fi.FieldName {
	case "TransactionType":
		v, ok := value.(int)
		if fi.Type != "UInt16" || !ok {
			return nil, fmt.Errorf("%w for %s: expected UInt16, got %s (%T)", ErrUnexpectedEnumValueType, fi.FieldName, fi.Type, value)
		}
		//nolint:gosec // G115: integer overflow conversion int -> int32, value is bounded by protocol
		return defs.GetTransactionTypeNameByTransactionTypeCode(int32(v))
	case "TransactionResult":
		v, ok := value.(int)
		if fi.Type != "UInt8" || !ok {
			return nil, fmt.Errorf("%w for %s: expected UInt8, got %s (%T)", ErrUnexpectedEnumValueType, fi.FieldName, fi.Type, value)
		}
		//nolint:gosec // G115: integer overflow conversion int -> int32, value is bounded by protocol
		return defs.GetTransactionResultNameByTransactionResultTypeCode(int32(v))
	case "LedgerEntryType":
		v, ok := value.(int)
		if fi.Type != "UInt16" || !ok {
			return nil, fmt.Errorf("%w for %s: expected UInt16, got %s (%T)", ErrUnexpectedEnumValueType, fi.FieldName, fi.Type, value)
		}
		//nolint:gosec // G115: integer overflow conversion int -> int32, value is bounded by protocol
		return defs.GetLedgerEntryTypeNameByLedgerEntryTypeCode(int32(v))
	case "PermissionValue":
		v, ok := value.(uint32)
		if fi.Type != "UInt32" || !ok {
			return nil, fmt.Errorf("%w for %s: expected UInt32, got %s (%T)", ErrUnexpectedEnumValueType, fi.FieldName, fi.Type, value)
		}
		// Convert permission value to permission name if available, otherwise return numeric value
		//nolint:gosec // G115: integer overflow conversion int -> int32, value is bounded by protocol
		if name, err := defs.GetDelegatablePermissionNameByValue(int32(v)); err == nil {
			return name, nil
		}
		return value, nil
	default:
		return value, nil
	}
}
