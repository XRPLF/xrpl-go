//revive:disable:var-naming
package types

import (
	"encoding/binary"
	"errors"
	"math"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
)

// UInt16 represents a 16-bit unsigned integer.
type UInt16 struct {
	definitions *definitions.Definitions
}

func (u *UInt16) defs() *definitions.Definitions {
	if u == nil {
		return definitions.Get()
	}
	return resolveDefinitions(u.definitions)
}

var _ fieldAwareEncoder = (*UInt16)(nil)

func parseUint16(value any) (uint16, error) {
	val, ok := typecheck.ToUint32(value)
	if !ok || val > math.MaxUint16 {
		return 0, ErrUInt16OutOfRange
	}
	return uint16(val), nil
}

func encodeUint16(val uint16) []byte {
	serialized := make([]byte, 2)
	binary.BigEndian.PutUint16(serialized, val)
	return serialized
}

func encodeResolvedEnum(value any, resolve func(any) (string, uint16, error)) ([]byte, error) {
	_, code, err := resolve(value)
	if err != nil {
		if errors.Is(err, definitions.ErrInvalidEnumValue) {
			return nil, ErrUInt16OutOfRange
		}
		return nil, err
	}
	return encodeUint16(code), nil
}

// FromJSON converts a numeric JSON value in [0, 65535] into a serialized 2-byte
// big-endian representation. Field-aware STObject serialization resolves
// TransactionType and LedgerEntryType enum names and codes against their
// respective tables in definitions.
func (u *UInt16) FromJSON(value any) ([]byte, error) {
	val, err := parseUint16(value)
	if err != nil {
		return nil, err
	}
	return encodeUint16(val), nil
}

func (u *UInt16) fromJSONForField(value any, fieldName string) ([]byte, error) {
	switch fieldName {
	case "TransactionType":
		return encodeResolvedEnum(value, u.defs().ResolveTransactionType)
	case "LedgerEntryType":
		return encodeResolvedEnum(value, u.defs().ResolveLedgerEntryType)
	default:
		return u.FromJSON(value)
	}
}

// ToJSON reads from a BinaryParser and converts the serialized byte data
// back into a JSON integer value. This method assumes the parser contains data representing
// a 16-bit unsigned integer. If the parsing fails, an error is returned.
func (u *UInt16) ToJSON(p interfaces.BinaryParser, _ DecodeContext) (any, error) {
	b, err := p.ReadBytes(2)
	if err != nil {
		return nil, err
	}
	return int(binary.BigEndian.Uint16(b)), nil
}
