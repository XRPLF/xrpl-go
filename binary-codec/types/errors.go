//revive:disable:var-naming
package types

import (
	"errors"
	"fmt"
)

var (
	errNotValidJSON = errors.New("not a valid json")
	// errUnknownFieldType is returned when a field definition names a type with no serializer.
	// Invariant failures are not part of the caller's errors.Is contract.
	// Export a sentinel when callers are expected to branch on it.
	errUnknownFieldType = errors.New("unknown field type")
	// errInvalidVLEncodedSTObject is returned when a variable-length STObject's declared
	// byte length does not match its content boundary and trailing ObjectEndMarker.
	errInvalidVLEncodedSTObject = errors.New("invalid variable-length STObject")
	// ErrInvalidCurrency is returned when a currency field or currency code is missing or invalid.
	ErrInvalidCurrency = errors.New("invalid currency")
	// ErrUnexpectedEnumValueType is returned when an enumerated field decodes to a value
	// whose wire or Go type does not match the enum's wire representation (for example under custom definitions).
	ErrUnexpectedEnumValueType = errors.New("unexpected enum value type")
	// ErrMaxNestingDepth is returned when a serialized field exceeds the maximum nesting depth.
	ErrMaxNestingDepth = errors.New("maximum nesting depth exceeded")
	// ErrDuplicateField is returned when a binary STObject contains the same field more than once.
	ErrDuplicateField = errors.New("duplicate field in STObject")
	// ErrUnexpectedEndMarker is returned when a marker cannot close the current object or array.
	ErrUnexpectedEndMarker = errors.New("unexpected end marker")
	// ErrMissingEndMarker is returned when input ends before a nested object or array closes.
	ErrMissingEndMarker = errors.New("missing end marker")
	// ErrDuplicateXAddressTag is returned when an X-address contains a tag and the transaction also defines the matching tag field.
	ErrDuplicateXAddressTag = errors.New("duplicate X-address tag")
	// ErrAccountIDTagNotAllowed is returned when an AccountID-typed field receives an X-address that carries an embedded tag.
	// Only top-level Account and Destination can carry an embedded tag (promoted to SourceTag/DestinationTag).
	ErrAccountIDTagNotAllowed = errors.New("AccountID field cannot have an associated tag")
	// ErrAccountIDNotString is returned when an AccountID field receives a non-string JSON value.
	ErrAccountIDNotString = errors.New("account ID must be a string")
	// ErrBlobNotString is returned when a Blob field receives a non-string JSON value.
	ErrBlobNotString = errors.New("blob must be a string")
	// ErrUInt8OutOfRange is returned when a value is outside the uint8 range (0-255).
	ErrUInt8OutOfRange = errors.New("value out of uint8 range (0-255)")
	// ErrInvalidUInt8Type is returned when a UInt8 field receives a value of an unsupported type (for example a string on a field other than TransactionResult).
	ErrInvalidUInt8Type = errors.New("invalid uint8 value type")
	// ErrUInt16OutOfRange is returned when a value is outside the uint16 range (0-65535).
	ErrUInt16OutOfRange = errors.New("value out of uint16 range (0-65535)")
	// ErrUInt32OutOfRange is returned when a value is outside the uint32 range (0-4294967295).
	ErrUInt32OutOfRange = errors.New("value out of uint32 range (0-4294967295)")
	// ErrInt32OutOfRange is returned when a value is outside the int32 range (-2147483648 to 2147483647).
	ErrInt32OutOfRange = errors.New("value out of int32 range (-2147483648 to 2147483647)")
	// ErrInvalidStringNumber is returned when a value contains only legal XRPL String Number characters
	// but does not match the grammar (e.g. "00.1", ".5", "1.", "1e", "", "-", "+1"). Distinct from
	// bigdecimal.ErrInvalidCharacter, which signals an out-of-set character.
	ErrInvalidStringNumber = errors.New("value is not a valid XRPL String Number")
)

// InvalidCodeError is a custom error type for invalid currency codes.
type InvalidCodeError struct {
	Disallowed string
}

// Error method for InvalidCodeError returns a formatted error string.
func (e *InvalidCodeError) Error() string {
	return fmt.Sprintf("'%s' is/are disallowed or invalid", e.Disallowed)
}

// Unwrap returns ErrInvalidCurrency so callers can match with errors.Is.
func (e *InvalidCodeError) Unwrap() error {
	return ErrInvalidCurrency
}
