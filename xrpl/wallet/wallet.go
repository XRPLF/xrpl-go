// Package wallet provides utilities for deriving and managing XRPL wallets,
// including keypair generation, address derivation, and offline transaction signing.
package wallet

import (
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/pkg/random"
	"github.com/XRPLF/xrpl-go/xrpl"
	"github.com/XRPLF/xrpl-go/xrpl/interfaces"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// EntropyOptions configures wallet derivation from raw 16-byte entropy.
type EntropyOptions struct {
	// Algorithm selects the cryptographic signing algorithm.
	// Defaults to crypto.ED25519() when nil (matching xrpl.js).
	Algorithm interfaces.CryptoImplementation
	// MasterAddress overrides the derived classic address for regular-key wallets.
	// Accepts a classic address or an untagged X-address (must not be ACCOUNT_ZERO).
	MasterAddress string
}

// Wallet is a utility for deriving a wallet composed of a keypair (publicKey/privateKey).
// It can be derived from a seed, mnemonic, entropy, or XLS-12 secret numbers,
// and supports offline signing and verification.
type Wallet struct {
	PublicKey      string
	PrivateKey     string
	ClassicAddress types.Address
	Seed           string
}

// New creates a new random Wallet. In order to make this a valid account on ledger, you must send XRP to it.
func New(alg interfaces.CryptoImplementation) (Wallet, error) {
	seed, err := keypairs.GenerateSeed(nil, alg, random.NewRandomizer())
	if err != nil {
		return Wallet{}, err
	}
	return FromSeed(seed, "")
}

// FromSeed derives a Wallet from a seed.
// If masterAddress is non-empty, it must be a valid classic address or untagged
// X-address that does not decode to ACCOUNT_ZERO.
func FromSeed(seed string, masterAddress string) (Wallet, error) {
	privKey, pubKey, err := keypairs.DeriveKeypair(seed, false)
	if err != nil {
		return Wallet{}, err
	}

	classicAddr, err := resolveClassicAddress(pubKey, masterAddress)
	if err != nil {
		return Wallet{}, err
	}

	return Wallet{
		PublicKey:      pubKey,
		PrivateKey:     privKey,
		Seed:           seed,
		ClassicAddress: classicAddr,
	}, nil
}

// FromSecret derives a Wallet from a secret (AKA a seed).
func FromSecret(seed string) (Wallet, error) {
	return FromSeed(seed, "")
}

// FromEntropy derives a Wallet from exactly 16 bytes of entropy, returning
// keypairs.ErrInvalidEntropyLength for any other length.
// When opts is nil or opts.Algorithm is nil, crypto.ED25519() is used (matching xrpl.js).
// When opts.MasterAddress is non-empty, it overrides the derived classic address for regular-key wallets.
func FromEntropy(entropy []byte, opts *EntropyOptions) (Wallet, error) {
	if len(entropy) != addresscodec.FamilySeedLength {
		return Wallet{}, fmt.Errorf("%w: expected %d bytes, got %d", keypairs.ErrInvalidEntropyLength, addresscodec.FamilySeedLength, len(entropy))
	}

	var alg interfaces.CryptoImplementation = crypto.ED25519()
	var masterAddress string
	if opts != nil {
		if opts.Algorithm != nil {
			alg = opts.Algorithm
		}
		masterAddress = opts.MasterAddress
	}

	seed, err := keypairs.GenerateSeed(entropy, alg, nil)
	if err != nil {
		return Wallet{}, err
	}
	return FromSeed(seed, masterAddress)
}

// IsValidSecret reports whether secret is a valid XRPL family seed.
func IsValidSecret(secret string) bool {
	_, _, err := addresscodec.DecodeSeed(secret)
	return err == nil
}

// GetAddress returns the classic address of the wallet.
func (w *Wallet) GetAddress() types.Address {
	return types.Address(w.ClassicAddress)
}

// GetXAddress returns the wallet's X-address for Mainnet (isTestnet=false) or
// Testnet (isTestnet=true), optionally embedding a 32-bit destination tag when tag is non-nil.
func (w *Wallet) GetXAddress(tag *uint32, isTestnet bool) (string, error) {
	var tagVal uint32
	hasTag := tag != nil
	if hasTag {
		tagVal = *tag
	}
	return addresscodec.ClassicAddressToXAddress(w.ClassicAddress.String(), tagVal, hasTag, isTestnet)
}

func decodeUntaggedAccount(address string, invalidErr, zeroErr error) (addresscodec.DecodedAddress, error) {
	decoded, err := addresscodec.DecodeAddress(address)
	if err != nil {
		if invalidErr != nil {
			return addresscodec.DecodedAddress{}, fmt.Errorf("%w: %w", invalidErr, err)
		}
		return addresscodec.DecodedAddress{}, err
	}

	if decoded.HasTag {
		if invalidErr != nil {
			return addresscodec.DecodedAddress{}, fmt.Errorf("%w: %w", invalidErr, ErrAddressHasTag)
		}
		return addresscodec.DecodedAddress{}, ErrAddressHasTag
	}

	if addresscodec.IsZeroAccountID(decoded.AccountID[:]) {
		return addresscodec.DecodedAddress{}, zeroErr
	}

	return decoded, nil
}

func decodeSignerAddress(address string) (addresscodec.DecodedAddress, error) {
	return decodeUntaggedAccount(address, xrpl.ErrInvalidSigner, transaction.ErrSignerAccountZero)
}

func resolveClassicAddress(pubKey, masterAddress string) (types.Address, error) {
	if masterAddress != "" {
		decoded, err := decodeUntaggedAccount(masterAddress, ErrInvalidMasterAddress, ErrMasterAddressZero)
		if err != nil {
			return "", err
		}
		return types.Address(decoded.Classic), nil
	}

	addr, err := keypairs.DeriveClassicAddress(pubKey)
	if err != nil {
		return "", err
	}
	return types.Address(addr), nil
}
