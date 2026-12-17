// Package interfaces defines the cryptographic operations used by XRPL wallets.
//
//revive:disable:var-naming
package interfaces

import "github.com/XRPLF/xrpl-go/address-codec/interfaces"

// CryptoImplementation is an interface that defines the methods for a crypto implementation.
type CryptoImplementation interface {
	interfaces.CryptoImplementation
}
