package types

import (
	"encoding/binary"
	"encoding/json"
	"errors"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
)

var (
	// ErrUnsupportedPermissionType is returned when the JSON type is unsupported for PermissionValue.
	ErrUnsupportedPermissionType = errors.New("unsupported JSON type for PermissionValue")
	// ErrPermissionValueOutOfRange is returned when the permission value cannot be coerced to a uint32 in the [0, 4294967295] range.
	ErrPermissionValueOutOfRange = errors.New("permission value out of uint32 range")
)

// PermissionValue represents a 32-bit unsigned integer permission value.
type PermissionValue struct {
	definitions *definitions.Definitions
}

// NewPermissionValueWithDefinitions returns a PermissionValue bound to defs.
// When defs is nil, it uses the default singleton definitions.
func NewPermissionValueWithDefinitions(defs *definitions.Definitions) *PermissionValue {
	return &PermissionValue{definitions: defs}
}

func (p *PermissionValue) defs() *definitions.Definitions {
	if p == nil {
		return definitions.Get()
	}
	return resolveDefinitions(p.definitions)
}

// FromJSON converts a JSON value into a serialized byte slice representing a 32-bit unsigned integer permission value.
// If the input value is a string, it's assumed to be a permission name, and the method will
// attempt to convert it into a corresponding permission value. If the conversion fails, an error is returned.
func (p *PermissionValue) FromJSON(value any) ([]byte, error) {
	if s, ok := value.(string); ok {
		pv, err := p.defs().GetDelegatablePermissionValueByName(s)
		if err != nil {
			return nil, err
		}
		value = pv
	}

	ui32, ok := typecheck.ToUint32(value)
	if !ok {
		switch value.(type) {
		case int, int8, int16, int32, int64, uint, uint64, float32, float64, json.Number:
			return nil, ErrPermissionValueOutOfRange
		default:
			return nil, ErrUnsupportedPermissionType
		}
	}

	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, ui32)
	return buf, nil
}

// ToJSON reads from a BinaryParser and converts the serialized byte data
// back into a JSON value. If a permission name is found for the value, it returns the name;
// otherwise, it returns the numeric value. If the parsing fails, an error is returned.
func (p *PermissionValue) ToJSON(parser interfaces.BinaryParser, _ DecodeContext) (any, error) {
	b, err := parser.ReadBytes(4)
	if err != nil {
		return nil, err
	}

	permissionValue := binary.BigEndian.Uint32(b)

	// #nosec G115
	if name, err := p.defs().GetDelegatablePermissionNameByValue(int32(permissionValue)); err == nil {
		return name, nil
	}

	return permissionValue, nil
}
