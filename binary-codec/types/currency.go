//revive:disable:var-naming
package types

import (
	"bytes"
	"encoding/hex"
	"errors"
	"regexp"

	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
)

var (
	// ErrMissingCurrencyLengthOption is retained for compatibility.
	//
	// Deprecated: Currency.ToJSON reads the fixed-width currency code.
	ErrMissingCurrencyLengthOption = errors.New("missing length option for Currency.ToJSON")
	// ErrInvalidCurrency is returned when the currency field is missing or invalid.
	ErrInvalidCurrency = errors.New("invalid currency")

	iouCodeRegex = regexp.MustCompile("^" + IOUCodeRegex + "$")
)

// Currency handles encoding and decoding of currency values in the binary codec.
type Currency struct{}

// FromJSON parses a JSON value into its binary currency representation.
func (c *Currency) FromJSON(json any) ([]byte, error) {
	if str, ok := json.(string); ok {
		return c.fromString(str)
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
		if iso != "XRP" && iouCodeRegex.Match(data[12:15]) {
			return iso
		}
	}

	return hexutil.EncodeToUpperHex(data)
}

func (c *Currency) fromString(str string) ([]byte, error) {
	if len(str) == 3 {
		var bytes [20]byte
		if str != "XRP" {
			isoBytes := []byte(str)
			copy(bytes[12:], isoBytes)
		}
		return bytes[:], nil
	}

	bytes, err := hex.DecodeString(str)
	if err != nil {
		return nil, err
	}

	return bytes, nil
}
