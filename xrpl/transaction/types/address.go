// Package types defines addresses, amounts, signatures and other XRPL transaction fields.
// CurrencyAmount represents XRP in drops, issued currencies and MPT amounts.
//
//revive:disable:var-naming
package types

// Address represents a classic XRPL account address as a string.
type Address string

// String returns the address as supplied.
func (a Address) String() string {
	return string(a)
}
