package wallet

import (
	"crypto/pbkdf2"
	"crypto/sha512"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/XRPLF/xrpl-go/pkg/hexutil"
	bip32 "github.com/bsv-blockchain/go-sdk/compat/bip32"
	"github.com/bsv-blockchain/go-sdk/compat/bip39"
	chaincfg "github.com/bsv-blockchain/go-sdk/transaction/chaincfg"
	"golang.org/x/text/unicode/norm"
)

const (
	defaultDerivationPath = "m/44'/144'/0'/0/0"
	legacyDerivationPath  = "m/44'/144'/0'/0/0"
)

var nilHDPrivateKeyID = [4]byte{0x00, 0x00, 0x00, 0x00}

// MnemonicOptions configures wallet derivation in FromMnemonic.
type MnemonicOptions struct {
	// MasterAddress overrides the derived classic address for regular-key wallets.
	// Accepts a classic address or an untagged X-address (must not be ACCOUNT_ZERO).
	MasterAddress string
	// DerivationPath is the BIP32 derivation path used for BIP39 mnemonics.
	// Accepted grammar: "m" or "m/<index>[']/...", where each index is an unsigned
	// base-10 integer in [0, 2^31-1] with an optional trailing "'" for hardened
	// derivation (the "h" suffix is rejected). Defaults to "m/44'/144'/0'/0/0" when empty.
	DerivationPath string
}

// FromMnemonic derives a secp256k1 wallet from a BIP39 mnemonic. Seed is empty.
// When upgrading, check the derived address against the funded account.
// Normalization and BIP32 derivation changed in v0.4.0. See [FromMnemonicLegacy].
// After NFKD normalization, words must be separated by single ASCII spaces.
// When opts is nil, the default BIP32 derivation path ("m/44'/144'/0'/0/0") and derived classic address are used.
func FromMnemonic(mnemonic string, opts *MnemonicOptions) (Wallet, error) {
	canonical, err := canonicalizeBIP39Mnemonic(mnemonic)
	if err != nil {
		return Wallet{}, err
	}

	path := defaultDerivationPath
	var masterAddress string
	if opts != nil {
		if opts.DerivationPath != "" {
			path = opts.DerivationPath
		}
		masterAddress = opts.MasterAddress
	}

	return deriveBIP39Wallet(canonical, path, masterAddress, false)
}

// FromMnemonicLegacy derives a Wallet with the FromMnemonic behavior
// of v0.1.13 through v0.3.1: it validates the words, derives the seed from
// the unmodified string (including any whitespace and without NFKD
// normalization), and reproduces the pre-v0.4.0 BIP32 hardened derivation bug
// for intermediate keys with a leading zero byte. Use it only to recover a
// wallet created by those versions and move its funds to the wallet that
// FromMnemonic derives.
//
// Deprecated: Use FromMnemonic. FromMnemonicLegacy is kept in all
// v0.4.x releases to allow migration, and it can be removed in v0.5.0 or any
// later release.
func FromMnemonicLegacy(mnemonic string) (Wallet, error) {
	return deriveBIP39Wallet(mnemonic, legacyDerivationPath, "", true)
}

func canonicalizeBIP39Mnemonic(mnemonic string) (string, error) {
	mnemonic = norm.NFKD.String(mnemonic)
	if strings.Join(strings.Fields(mnemonic), " ") != mnemonic {
		return "", ErrNonCanonicalMnemonic
	}
	return mnemonic, nil
}

// deriveBIP39Wallet validates the BIP39 words and derivation path, derives the
// secp256k1 keypair at the given BIP32 path from the mnemonic string, and
// resolves the classic address from masterAddress or the derived public key.
// When legacy is true, it reproduces v0.1.13..v0.3.1 derivation: raw-string PBKDF2 without
// NFKD normalization and ChildNonStandard BIP32 derivation.
func deriveBIP39Wallet(mnemonic, derivationPath, masterAddress string, legacy bool) (Wallet, error) {
	if legacy {
		// go-sdk v1.7.12 normalizes words with NFKD inside bip39.IsMnemonicValid,
		// whereas v0.1.13..v0.3.1 matched each strings.Fields token literally
		// against the active wordlist. Check literal membership so full-width
		// letters are still rejected while non-ASCII whitespace and custom
		// composed wordlists keep v0.1.13..v0.3.1 behavior.
		wordList := bip39.GetWordList()
		for word := range strings.FieldsSeq(mnemonic) {
			if !slices.Contains(wordList, word) {
				return Wallet{}, bip39.ErrInvalidMnemonic
			}
		}
	}
	if !bip39.IsMnemonicValid(mnemonic) {
		return Wallet{}, bip39.ErrInvalidMnemonic
	}

	path, err := parseDerivationPath(derivationPath)
	if err != nil {
		return Wallet{}, err
	}

	var seed []byte
	if legacy {
		// v0.1.13..v0.3.1 hashed the raw mnemonic bytes without NFKD normalization.
		seed, err = pbkdf2.Key(sha512.New, mnemonic, []byte("mnemonic"), 2048, 64)
		if err != nil {
			return Wallet{}, fmt.Errorf("derive legacy BIP39 seed: %w", err)
		}
	} else {
		seed = bip39.NewSeed(mnemonic, "")
	}

	params := &chaincfg.Params{
		HDPrivateKeyID: nilHDPrivateKeyID,
	}
	masterKey, err := bip32.NewMaster(seed, params)
	if err != nil {
		return Wallet{}, fmt.Errorf("derive BIP32 master key: %w", err)
	}

	key := masterKey
	for i, childNum := range path {
		if legacy {
			//nolint:staticcheck // SA1019: FromMnemonicLegacy intentionally reproduces v0.1.13..v0.3.1 derivation.
			key, err = key.ChildNonStandard(childNum)
		} else {
			key, err = key.Child(childNum)
		}
		if err != nil {
			return Wallet{}, fmt.Errorf("derive BIP32 child key at depth %d: %w", i+1, err)
		}
	}

	// Convert the private key to the format expected by the XRPL library.
	ecPriv, err := key.ECPrivKey()
	if err != nil {
		return Wallet{}, fmt.Errorf("extract BIP32 private key: %w", err)
	}

	privKey := "00" + hexutil.EncodeToUpperHex(ecPriv.Serialize())
	pubKey := hexutil.EncodeToUpperHex(ecPriv.PubKey().Compressed())

	classicAddr, err := resolveClassicAddress(pubKey, masterAddress)
	if err != nil {
		return Wallet{}, err
	}

	return Wallet{
		PublicKey:      pubKey,
		PrivateKey:     privKey,
		ClassicAddress: classicAddr,
	}, nil
}

func parseDerivationPath(path string) ([]uint32, error) {
	if path == "m" {
		return nil, nil
	}
	rest, ok := strings.CutPrefix(path, "m/")
	if !ok || rest == "" {
		return nil, fmt.Errorf("%w: %q", ErrInvalidDerivationPath, path)
	}

	segments := strings.Split(rest, "/")
	indices := make([]uint32, 0, len(segments))
	for _, seg := range segments {
		if seg == "" {
			return nil, fmt.Errorf("%w: empty segment in %q", ErrInvalidDerivationPath, path)
		}

		numStr, hardened := strings.CutSuffix(seg, "'")
		val, err := strconv.ParseUint(numStr, 10, 31)
		if err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return nil, fmt.Errorf("%w: index %q out of range", ErrInvalidDerivationPath, seg)
			}
			return nil, fmt.Errorf("%w: invalid segment %q", ErrInvalidDerivationPath, seg)
		}

		idx := uint32(val)
		if hardened {
			idx += bip32.HardenedKeyStart
		}
		indices = append(indices, idx)
	}

	return indices, nil
}
