//revive:disable:var-naming
package types

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
)

const (
	// standardCurrencyChars matches xrpld's kIsoCharSet in src/libxrpl/protocol/UintTypes.cpp.
	standardCurrencyChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789<>(){}[]|?!@#$%^&*"
	badCurrencyHex        = "0000000000000000000000005852500000000000"
)

// ErrMissingCurrencyLengthOption is retained for compatibility.
//
// Deprecated: Currency.ToJSON reads the fixed-width currency code.
var ErrMissingCurrencyLengthOption = errors.New("missing length option for Currency.ToJSON")

// Currency handles encoding and decoding of currency values in the binary codec.
type Currency struct{}

// FromJSON parses a JSON value into its binary currency representation.
func (c *Currency) FromJSON(json any) ([]byte, error) {
	if str, ok := json.(string); ok {
		return encodeCurrencyCode(str, true)
	}
	return nil, ErrInvalidCurrency
}

// ToJSON reads the 20-byte XRPL currency code and returns its JSON representation.
func (c *Currency) ToJSON(p interfaces.BinaryParser, _ DecodeContext) (any, error) {
	currencyBytes, err := p.ReadBytes(20)
	if err != nil {
		return nil, err
	}

	return decodeCurrencyCode(currencyBytes), nil
}

// EncodeIssuedCurrencyCode serializes an issued currency code to its 20-byte XRPL representation.
// The currency code must be 3 allowed standard ASCII characters or 40 hex characters.
// Native "XRP", the all-zero XRP hex code (0000000000000000000000000000000000000000),
// and the reserved ISO-encoded XRP code (0000000000000000000000005852500000000000) are rejected.
func EncodeIssuedCurrencyCode(currency string) ([]byte, error) {
	return encodeCurrencyCode(currency, false)
}

func encodeCurrencyCode(currency string, allowXRP bool) ([]byte, error) {
	if currency == badCurrencyHex {
		return nil, &InvalidCodeError{Disallowed: "XRP uppercase"}
	}
	if currency == "XRP" {
		if allowXRP {
			return make([]byte, 20), nil
		}
		return nil, &InvalidCodeError{Disallowed: "XRP uppercase"}
	}

	switch len(currency) {
	case 3:
		if !isValidStandardCurrencyCode([]byte(currency)) {
			return nil, &InvalidCodeError{Disallowed: currency}
		}
		currencyBytes := make([]byte, 20)
		copy(currencyBytes[12:], currency)
		return currencyBytes, nil
	case 40:
		decodedHex, err := hex.DecodeString(currency)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", &InvalidCodeError{Disallowed: currency}, err)
		}
		if !allowXRP && bytes.Equal(decodedHex, XRPBytes) {
			return nil, &InvalidCodeError{Disallowed: currency}
		}
		return decodedHex, nil
	default:
		return nil, &InvalidCodeError{Disallowed: currency}
	}
}

func isValidStandardCurrencyCode(currency []byte) bool {
	if len(currency) != 3 {
		return false
	}
	for _, b := range currency {
		if strings.IndexByte(standardCurrencyChars, b) < 0 {
			return false
		}
	}
	return true
}

func isStandardCurrencySlot(data []byte) bool {
	return len(data) == len(XRPBytes) &&
		bytes.Equal(data[0:12], XRPBytes[0:12]) &&
		bytes.Equal(data[15:20], XRPBytes[15:20])
}

// decodeCurrencyCode decodes a 20-byte XRPL currency code into "XRP",
// a 3-character standard code (preserving case), or a 40-character uppercase hex string.
func decodeCurrencyCode(data []byte) string {
	if bytes.Equal(data, XRPBytes) {
		return "XRP"
	}

	if isStandardCurrencySlot(data) {
		iso := string(data[12:15])
		if iso != "XRP" && isValidStandardCurrencyCode(data[12:15]) {
			return iso
		}
	}

	return hexutil.EncodeToUpperHex(data)
}
