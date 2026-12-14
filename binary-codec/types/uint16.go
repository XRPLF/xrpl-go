//revive:disable:var-naming
package types

import (
	"encoding/binary"
	"encoding/json"
	"math"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
)

// UInt16 represents a 16-bit unsigned integer.
type UInt16 struct{}

var _ fieldAwareEncoder = (*UInt16)(nil)

func parseUint16(value any) (uint16, error) {
	val, ok := typecheck.ToUint32(value)
	if !ok || val > math.MaxUint16 {
		return 0, ErrUInt16OutOfRange
	}
	return uint16(val), nil
}

func enumName(value any) (string, bool) {
	if _, ok := value.(json.Number); ok {
		return "", false
	}
	return typecheck.ToString(value)
}

func encodeEnumCode(tc int32) ([]byte, error) {
	if tc < 0 || tc > math.MaxUint16 {
		return nil, ErrUInt16OutOfRange
	}
	return encodeUint16(uint16(tc)), nil
}

func encodeUint16(val uint16) []byte {
	serialized := make([]byte, 2)
	binary.BigEndian.PutUint16(serialized, val)
	return serialized
}

func (u *UInt16) fromJSONEnum(
	value any,
	codeByName func(string) (int32, error),
	nameByCode func(int32) (string, error),
) ([]byte, error) {
	if stringValue, ok := enumName(value); ok {
		tc, err := codeByName(stringValue)
		if err != nil {
			return nil, err
		}
		return encodeEnumCode(tc)
	}

	val, err := parseUint16(value)
	if err != nil {
		return nil, err
	}
	if _, err := nameByCode(int32(val)); err != nil {
		return nil, err
	}
	return encodeUint16(val), nil
}

// FromJSON converts a JSON value into a serialized byte slice representing a 16-bit unsigned integer.
// If the input value has a string underlying type, it is treated as a transaction type or ledger entry type name.
// The method returns an error when the name does not have a corresponding type code.
func (u *UInt16) FromJSON(value any) ([]byte, error) {
	if stringValue, ok := enumName(value); ok {
		tc, err := definitions.Get().GetTransactionTypeCodeByTransactionTypeName(stringValue)
		if err != nil {
			tc, err = definitions.Get().GetLedgerEntryTypeCodeByLedgerEntryTypeName(stringValue)
			if err != nil {
				return nil, err
			}
		}
		return encodeEnumCode(tc)
	}

	val, err := parseUint16(value)
	if err != nil {
		return nil, err
	}
	return encodeUint16(val), nil
}

func (u *UInt16) fromJSONForField(value any, fieldName string) ([]byte, error) {
	switch fieldName {
	case "TransactionType":
		return u.fromJSONEnum(
			value,
			definitions.Get().GetTransactionTypeCodeByTransactionTypeName,
			definitions.Get().GetTransactionTypeNameByTransactionTypeCode,
		)
	case "LedgerEntryType":
		return u.fromJSONEnum(
			value,
			definitions.Get().GetLedgerEntryTypeCodeByLedgerEntryTypeName,
			definitions.Get().GetLedgerEntryTypeNameByLedgerEntryTypeCode,
		)
	default:
		val, err := parseUint16(value)
		if err != nil {
			return nil, err
		}
		return encodeUint16(val), nil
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
