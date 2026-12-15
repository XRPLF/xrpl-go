//revive:disable:var-naming
package types

import (
	"github.com/XRPLF/xrpl-go/binary-codec/types/interfaces"
)

const zeroHash128Hex = "00000000000000000000000000000000"

// Hash128 struct represents a 128-bit hash.
type Hash128 struct {
	hashI
}

// NewHash128 is a constructor for creating a new 128-bit hash.
func NewHash128() *Hash128 {
	return &Hash128{
		newHash(16),
	}
}

// FromJSON converts a 32-character hexadecimal string or an empty string
// (representing an unset all-zero Hash128, matching xrpl.js and xrpl-py) into 16 bytes.
func (h Hash128) FromJSON(json any) ([]byte, error) {
	if v, ok := json.(string); ok && v == "" {
		return make([]byte, h.getLength()), nil
	}
	return h.hashI.FromJSON(json)
}

// ToJSON reads 16 bytes from the parser and returns the uppercase hexadecimal string,
// or an empty string when all 16 bytes are zero (matching xrpl.js and xrpl-py).
func (h Hash128) ToJSON(p interfaces.BinaryParser, ctx DecodeContext) (any, error) {
	res, err := h.hashI.ToJSON(p, ctx)
	if err != nil {
		return nil, err
	}
	if s, ok := res.(string); ok && s == zeroHash128Hex {
		return "", nil
	}
	return res, nil
}
