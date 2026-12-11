package wallet

import (
	"errors"
	"fmt"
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

// FromMnemonic derives a Wallet from a BIP39 mnemonic.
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

	return deriveBIP39Wallet(canonical, path, masterAddress)
}

// FromMnemonicLegacy derives a Wallet with the FromMnemonic behavior
// of v0.1.13 through v0.3.1: it validates the words but derives the seed from
// the unmodified string, including any whitespace and without NFKD
// normalization. Use it only to recover a wallet created by those versions and
// move its funds to the wallet that FromMnemonic derives.
//
// Deprecated: Use FromMnemonic. FromMnemonicLegacy is kept in all
// v0.4.x releases to allow migration, and it can be removed in v0.5.0 or any
// later release.
func FromMnemonicLegacy(mnemonic string) (Wallet, error) {
	return deriveBIP39Wallet(mnemonic, legacyDerivationPath, "")
}

func canonicalizeBIP39Mnemonic(mnemonic string) (string, error) {
	mnemonic = norm.NFKD.String(mnemonic)
	if strings.Join(strings.Fields(mnemonic), " ") != mnemonic {
		return "", ErrNonCanonicalMnemonic
	}
	return mnemonic, nil
}

// deriveBIP39Wallet validates the BIP39 words, derivation path, and optional master address,
// then derives the secp256k1 wallet at the given BIP32 path from the unmodified mnemonic string.
func deriveBIP39Wallet(mnemonic, derivationPath, masterAddress string) (Wallet, error) {
	if !bip39.IsMnemonicValid(mnemonic) {
		return Wallet{}, bip39.ErrInvalidMnemonic
	}

	path, err := parseDerivationPath(derivationPath)
	if err != nil {
		return Wallet{}, err
	}

	classicAddr, err := decodeMasterAddress(masterAddress)
	if err != nil {
		return Wallet{}, err
	}

	seed := bip39.NewSeed(mnemonic, "")

	params := &chaincfg.Params{
		HDPrivateKeyID: nilHDPrivateKeyID,
	}
	masterKey, err := bip32.NewMaster(seed, params)
	if err != nil {
		return Wallet{}, err
	}

	key := masterKey
	for _, childNum := range path {
		key, err = key.Child(childNum)
		if err != nil {
			return Wallet{}, err
		}
	}

	// Convert the private key to the format expected by the XRPL library.
	ecPriv, err := key.ECPrivKey()
	if err != nil {
		return Wallet{}, err
	}

	privKey := fmt.Sprintf("00%s", strings.ToUpper(ecPriv.Hex()))
	pubKey := hexutil.EncodeToUpperHex(ecPriv.PubKey().Compressed())

	return newWalletFromKeys(pubKey, privKey, "", classicAddr)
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
