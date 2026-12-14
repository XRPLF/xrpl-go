// Package wallet provides utilities for deriving and managing XRPL wallets,
// including keypair generation, address derivation, and offline transaction signing.
package wallet

import (
	"encoding/hex"
	"fmt"
	"maps"
	"reflect"
	"strings"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
	"github.com/XRPLF/xrpl-go/pkg/random"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/hash"
	"github.com/XRPLF/xrpl-go/xrpl/interfaces"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	bip32 "github.com/bsv-blockchain/go-sdk/compat/bip32"
	"github.com/bsv-blockchain/go-sdk/compat/bip39"
	chaincfg "github.com/bsv-blockchain/go-sdk/transaction/chaincfg"
	"golang.org/x/text/unicode/norm"
)

var nilHDPrivateKeyID = [4]byte{0x00, 0x00, 0x00, 0x00}

// Wallet is a utility for deriving a wallet composed of a keypair (publicKey/privateKey).
// It can be derived from a seed, mnemonic, or entropy, and supports offline signing and verification.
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
func FromSeed(seed string, masterAddress string) (Wallet, error) {
	privKey, pubKey, err := keypairs.DeriveKeypair(seed, false)
	if err != nil {
		return Wallet{}, err
	}

	var classicAddr types.Address

	if masterAddress != "" {
		classicAddr, err = ensureClassicAddress(masterAddress)
		if err != nil {
			return Wallet{}, err
		}
	} else {
		addr, err := keypairs.DeriveClassicAddress(pubKey)
		if err != nil {
			return Wallet{}, err
		}
		classicAddr = types.Address(addr)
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

// FromMnemonic derives a Wallet from a BIP39 mnemonic.
// After NFKD normalization, words must be separated by single ASCII spaces.
func FromMnemonic(mnemonic string) (*Wallet, error) {
	mnemonic = norm.NFKD.String(mnemonic)
	if strings.Join(strings.Fields(mnemonic), " ") != mnemonic {
		return nil, ErrNonCanonicalMnemonic
	}

	return walletFromMnemonic(mnemonic)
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
func FromMnemonicLegacy(mnemonic string) (*Wallet, error) {
	return walletFromMnemonic(mnemonic)
}

// walletFromMnemonic validates the BIP39 words and derives the wallet at
// m/44'/144'/0'/0/0 from the seed of the given string, without changing it.
func walletFromMnemonic(mnemonic string) (*Wallet, error) {
	if !bip39.IsMnemonicValid(mnemonic) {
		return nil, bip39.ErrInvalidMnemonic
	}

	seed := bip39.NewSeed(mnemonic, "")

	params := &chaincfg.Params{
		HDPrivateKeyID: nilHDPrivateKeyID,
	}
	masterKey, err := bip32.NewMaster(seed, params)
	if err != nil {
		return nil, err
	}

	// Derive the key using the path m/44'/144'/0'/0/0
	path := []uint32{
		44 + bip32.HardenedKeyStart,
		144 + bip32.HardenedKeyStart,
		bip32.HardenedKeyStart,
		0,
		0,
	}

	key := masterKey
	for _, childNum := range path {
		key, err = key.Child(childNum)
		if err != nil {
			return nil, err
		}
	}

	// Convert the private key to the format expected by the XRPL library
	ecPriv, err := key.ECPrivKey()
	if err != nil {
		return nil, err
	}

	privKey := strings.ToUpper(ecPriv.Hex())
	pubKey := hexutil.EncodeToUpperHex(ecPriv.PubKey().Compressed())

	// Derive classic address
	classicAddr, err := keypairs.DeriveClassicAddress(pubKey)
	if err != nil {
		return nil, err
	}

	return &Wallet{
		PublicKey:      pubKey,
		PrivateKey:     fmt.Sprintf("00%s", privKey),
		ClassicAddress: types.Address(classicAddr),
		Seed:           "", // We don't have the seed in this case
	}, nil
}

// Sign signs a transaction offline, returning the signed transaction blob and its transaction hash.
// The transaction is signed using a shallow copy of tx; top-level fields on tx are not mutated,
// but callers must not mutate nested maps or slices concurrently while signing.
// It returns ErrNilTransaction for a nil map, ErrInvalidSignedTransaction for a standalone inner
// Batch transaction, ErrTransactionAlreadySigned when tx already carries a non-empty TxnSignature
// or non-nil Signers, and ErrAmountAndDeliverMaxMustBeIdentical for Payments with conflicting
// Amount and DeliverMax values (normalizing DeliverMax to Amount on the copy).
// TODO: Refactor to accept a `Transaction` object instead of a map.
func (w *Wallet) Sign(tx map[string]any) (string, string, error) {
	signTx, err := prepareTransactionForSigning(tx)
	if err != nil {
		return "", "", err
	}

	signTx["SigningPubKey"] = w.PublicKey

	encodedTx, err := binarycodec.EncodeForSigning(signTx)
	if err != nil {
		return "", "", err
	}

	txHash, err := w.computeSignature(encodedTx)
	if err != nil {
		return "", "", err
	}

	signTx["TxnSignature"] = txHash

	txBlob, err := binarycodec.Encode(signTx)
	if err != nil {
		return "", "", err
	}

	txHash, err = hash.SignTxBlob(txBlob)
	if err != nil {
		return "", "", err
	}

	return txBlob, txHash, nil
}

// GetAddress returns the classic address of the wallet.
func (w *Wallet) GetAddress() types.Address {
	return types.Address(w.ClassicAddress)
}

// Multisign signs a multisigned transaction offline, returning the signed transaction blob and its transaction hash.
// The transaction is signed using a shallow copy of tx; top-level fields on tx are not mutated,
// but callers must not mutate nested maps or slices concurrently while signing.
// It returns ErrNilTransaction for a nil map, ErrInvalidSignedTransaction for a standalone inner
// Batch transaction, ErrTransactionAlreadySigned when tx already carries a non-empty TxnSignature
// or non-nil Signers, and ErrAmountAndDeliverMaxMustBeIdentical for Payments with conflicting
// Amount and DeliverMax values (normalizing DeliverMax to Amount on the copy).
func (w *Wallet) Multisign(tx map[string]any) (string, string, error) {
	signTx, err := prepareTransactionForSigning(tx)
	if err != nil {
		return "", "", err
	}

	// For regular multisigning, SigningPubKey must be empty per XRPL protocol.
	signTx["SigningPubKey"] = ""
	encodedTx, err := binarycodec.EncodeForMultisigning(signTx, w.ClassicAddress.String())
	if err != nil {
		return "", "", err
	}

	txHash, err := w.computeSignature(encodedTx)
	if err != nil {
		return "", "", err
	}

	signer := types.Signer{
		SignerData: types.SignerData{
			Account:       w.ClassicAddress,
			TxnSignature:  txHash,
			SigningPubKey: w.PublicKey,
		},
	}

	signTx["Signers"] = []any{signer.Flatten()}
	blob, err := binarycodec.Encode(signTx)
	if err != nil {
		return "", "", err
	}
	blobHash, err := hash.SignTxBlob(blob)
	if err != nil {
		return "", "", err
	}

	return blob, blobHash, nil
}

// prepareTransactionForSigning clones tx and runs offline signing preflight:
// it rejects nil maps, standalone inner Batch transactions, transactions that
// already carry a non-empty TxnSignature or non-nil Signers, and Payments with
// conflicting Amount and DeliverMax values. Empty/nil TxnSignature and nil
// Signers (including typed nil slices) are stripped on the clone (matching
// xrpl.js). For Payments with DeliverMax, it normalizes DeliverMax to Amount
// on the returned shallow copy without mutating tx.
func prepareTransactionForSigning(tx map[string]any) (map[string]any, error) {
	if tx == nil {
		return nil, ErrNilTransaction
	}
	if clientinternal.IsInnerBatchTransaction(tx) {
		return nil, fmt.Errorf("%w: inner Batch transactions cannot be signed standalone", ErrInvalidSignedTransaction)
	}
	if carriesSignature(tx) {
		return nil, ErrTransactionAlreadySigned
	}

	signTx := maps.Clone(tx)
	delete(signTx, "TxnSignature")
	delete(signTx, "Signers")

	if err := clientinternal.NormalizePaymentDeliverMax(signTx); err != nil {
		return nil, err
	}

	return signTx, nil
}

func carriesSignature(tx map[string]any) bool {
	if sig, present := tx["TxnSignature"]; present && !isEmptyOrNilSignature(sig) {
		return true
	}
	if signers, present := tx["Signers"]; present && !isNilSigners(signers) {
		return true
	}
	return false
}

func isEmptyOrNilSignature(v any) bool {
	switch s := v.(type) {
	case nil:
		return true
	case *string:
		return s == nil
	default:
		str, ok := typecheck.ToString(v)
		return ok && str == ""
	}
}

func isNilSigners(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Slice && rv.IsNil()
}

// Computes the signature of a transaction.
// Returns the signature of the transaction. If an error occurs, it will return an error.
func (w *Wallet) computeSignature(encodedTx string) (string, error) {
	hexTx, err := hex.DecodeString(encodedTx)
	if err != nil {
		return "", err
	}

	txHash, err := keypairs.Sign(string(hexTx), w.PrivateKey)
	if err != nil {
		return "", err
	}

	return txHash, nil
}

// ComputeSignature is the public wrapper for computeSignature, exposed for
// external dual-signing use cases (e.g., XLS-66 LoanSet transactions).
func (w *Wallet) ComputeSignature(encodedTx string) (string, error) {
	return w.computeSignature(encodedTx)
}

// Ensures that the address is a classic address.
// If the address is an x-address without a tag, it will be converted to a classic address.
// If the address is not a classic address, it will be returned as is.
func ensureClassicAddress(account string) (types.Address, error) {
	if ok := addresscodec.IsValidXAddress(account); ok {
		classicAddr, _, hasTag, _, err := addresscodec.XAddressToClassicAddress(account)
		if err != nil {
			return "", err
		}

		if hasTag {
			return "", ErrAddressHasTag
		}

		return types.Address(classicAddr), nil
	}

	return types.Address(account), nil
}

func decodeTaglessNonZeroAddress(address string, invalidErr, zeroErr error) (addresscodec.DecodedAddress, error) {
	decoded, err := addresscodec.DecodeAddress(address)
	if err != nil {
		if invalidErr != nil {
			return addresscodec.DecodedAddress{}, fmt.Errorf("%w: %w", invalidErr, err)
		}
		return addresscodec.DecodedAddress{}, err
	}
	if decoded.HasTag {
		return addresscodec.DecodedAddress{}, ErrAddressHasTag
	}
	if addresscodec.IsZeroAccountID(decoded.AccountID[:]) {
		return addresscodec.DecodedAddress{}, zeroErr
	}
	return decoded, nil
}

// Verifies a signed transaction offline.
// Returns a boolean indicating if the transaction is valid and an error if it is not.
// If the transaction is signed with a public key, the public key must match the one in the transaction.
// func (w *Wallet) VerifyTransaction(tx map[string]any) (bool, error) {
// 	return false, errors.New("not implemented")
// }

// // Gets an X-address in Testnet/Mainnet format.
// func (w *Wallet) GetXAddress() (string, error) {
// 	return "", errors.New("not implemented")
// }
