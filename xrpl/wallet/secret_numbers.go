package wallet

import (
	"encoding/binary"
	"fmt"
	"math"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/interfaces"
)

const (
	secretNumberBlocks      = 8
	secretNumberBlockDigits = 6
	secretNumberTotalDigits = secretNumberBlocks * secretNumberBlockDigits
)

// SecretNumbersOptions configures wallet derivation from XLS-12 secret numbers.
type SecretNumbersOptions struct {
	// Algorithm selects the cryptographic signing algorithm.
	// Defaults to crypto.SECP256K1() when nil, matching xrpl.js
	// (walletFromSecretNumbers) and Xaman (Xumm). Note that xrpl-py,
	// @xrplf/secret-numbers, and FromEntropy default to crypto.ED25519();
	// pass crypto.ED25519() explicitly when recovering an Ed25519 wallet.
	Algorithm interfaces.CryptoImplementation
	// MasterAddress overrides the derived classic address for regular-key wallets.
	// Accepts a classic address or an untagged X-address (must not be ACCOUNT_ZERO).
	MasterAddress string
}

// FromSecretNumbers derives a Wallet from an XLS-12 secret-numbers string
// containing exactly 48 ASCII digits (8 blocks of 6 digits).
//
// All non-digit characters are ignored when extracting digits (matching
// @xrplf/secret-numbers), supporting whitespace-, hyphen-, comma-, and
// NBSP-separated strings, lettered blocks ("A."-"H."), and "xrplsn:" QR strings.
// Each 5-digit block payload must fit in a uint16 (<= 65535); out-of-range
// blocks are rejected instead of silently truncating overflow bits.
//
// When opts is nil or opts.Algorithm is nil, crypto.SECP256K1() is used by
// default to match Xaman (Xumm) and xrpl.js walletFromSecretNumbers. Note that
// xrpl-py, @xrplf/secret-numbers, and FromEntropy default to crypto.ED25519();
// pass opts.Algorithm = crypto.ED25519() when recovering an Ed25519 wallet.
// The resulting Wallet.Seed is encoded with the selected algorithm so
// FromSeed(w.Seed, "") derives the same keypair.
func FromSecretNumbers(secretNumbers string, opts *SecretNumbersOptions) (Wallet, error) {
	digits, err := extractSecretNumberDigits(secretNumbers)
	if err != nil {
		return Wallet{}, err
	}

	var entropy [addresscodec.FamilySeedLength]byte
	for i := range uint32(secretNumberBlocks) {
		start := i * secretNumberBlockDigits
		val, err := decodeSecretNumberBlock(i, digits[start:start+secretNumberBlockDigits])
		if err != nil {
			return Wallet{}, err
		}
		binary.BigEndian.PutUint16(entropy[i*2:(i+1)*2], val)
	}

	return walletFromSecretNumberEntropy(entropy[:], opts)
}

// FromSecretNumberBlocks derives a Wallet from eight 6-digit XLS-12 secret-number blocks.
//
// Each element must contain exactly 6 ASCII digits whose 5-digit payload fits
// in a uint16 (<= 65535) and satisfies the XLS-12 block checksum.
//
// Algorithm defaulting follows the same rule as FromSecretNumbers: nil defaults
// to crypto.SECP256K1() (matching Xaman and xrpl.js walletFromSecretNumbers),
// while xrpl-py, @xrplf/secret-numbers, and FromEntropy default to crypto.ED25519().
func FromSecretNumberBlocks(blocks []string, opts *SecretNumbersOptions) (Wallet, error) {
	if len(blocks) != secretNumberBlocks {
		return Wallet{}, fmt.Errorf("%w: expected %d blocks of %d digits, got %d blocks", ErrInvalidSecretNumbers, secretNumberBlocks, secretNumberBlockDigits, len(blocks))
	}

	var entropy [addresscodec.FamilySeedLength]byte
	for i := range uint32(secretNumberBlocks) {
		val, err := decodeSecretNumberBlock(i, []byte(blocks[i]))
		if err != nil {
			return Wallet{}, err
		}
		binary.BigEndian.PutUint16(entropy[i*2:(i+1)*2], val)
	}

	return walletFromSecretNumberEntropy(entropy[:], opts)
}

func extractSecretNumberDigits(secret string) ([secretNumberTotalDigits]byte, error) {
	var digits [secretNumberTotalDigits]byte
	count := 0
	for i := range len(secret) {
		c := secret[i]
		if c >= '0' && c <= '9' {
			if count < secretNumberTotalDigits {
				digits[count] = c
			}
			count++
		}
	}

	if count != secretNumberTotalDigits {
		return [secretNumberTotalDigits]byte{}, fmt.Errorf("%w: expected %d digits, got %d", ErrInvalidSecretNumbers, secretNumberTotalDigits, count)
	}

	return digits, nil
}

func decodeSecretNumberBlock(index uint32, block []byte) (uint16, error) {
	if len(block) != secretNumberBlockDigits {
		return 0, fmt.Errorf("%w: block %d must have %d digits, got %d", ErrInvalidSecretNumbers, index, secretNumberBlockDigits, len(block))
	}

	var val uint32
	for j := range secretNumberBlockDigits - 1 {
		if block[j] < '0' || block[j] > '9' {
			return 0, fmt.Errorf("%w: block %d contains non-digit character", ErrInvalidSecretNumbers, index)
		}
		val = val*10 + uint32(block[j]-'0')
	}

	last := block[secretNumberBlockDigits-1]
	if last < '0' || last > '9' {
		return 0, fmt.Errorf("%w: block %d contains non-digit character", ErrInvalidSecretNumbers, index)
	}

	if val > math.MaxUint16 {
		return 0, fmt.Errorf("%w: block %d exceeds maximum uint16 (%d)", ErrInvalidSecretNumbers, index, math.MaxUint16)
	}

	checksum := uint32(last - '0')
	expectedChecksum := (val * (index*2 + 1)) % 9
	if checksum != expectedChecksum {
		return 0, fmt.Errorf("%w: block %d", ErrInvalidSecretNumbersChecksum, index)
	}

	return uint16(val), nil
}

func walletFromSecretNumberEntropy(entropy []byte, opts *SecretNumbersOptions) (Wallet, error) {
	entropyOpts := &EntropyOptions{
		Algorithm: crypto.SECP256K1(),
	}
	if opts != nil {
		if opts.Algorithm != nil {
			entropyOpts.Algorithm = opts.Algorithm
		}
		entropyOpts.MasterAddress = opts.MasterAddress
	}

	return FromEntropy(entropy, entropyOpts)
}
