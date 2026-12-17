// Package types encodes and decodes individual XRPL fields, objects and arrays.
// Use DecodeContext to pass a field name or a variable-length prefix to a decoder.
//
//revive:disable:var-naming
package types

// Hash192 struct represents a 192-bit hash.
type Hash192 struct {
	hashI
}

// NewHash192 is a constructor for creating a new 192-bit hash.
func NewHash192() *Hash192 {
	return &Hash192{newHash(24)}
}
