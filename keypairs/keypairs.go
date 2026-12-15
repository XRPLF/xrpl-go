package keypairs

import (
	"encoding/hex"
	"errors"
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/keypairs/interfaces"
	xrplcrypto "github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

const (
	// verificationMessage is the message that is used to verify the signature of the derived keypair.
	// Only used for testing purposes.
	verificationMessage = "This test message should verify."
)

// GenerateSeed generates a seed from raw entropy, a crypto algorithm implementation and a randomizer.
// If entropy is nil or empty, it generates a random seed using r, r must be non-nil in that case
// (otherwise ErrRandomizerRequired is returned). When entropy is provided it must be exactly
// addresscodec.FamilySeedLength bytes and r is not consulted, so callers may pass nil for r.
// Do not pass passphrases directly. For deterministic passphrase-based seeds, hash or KDF the
// passphrase outside this function and pass exactly 16 derived bytes.
// The seed is encoded using the addresscodec package.
func GenerateSeed(entropy []byte, alg interfaces.KeypairCryptoAlg, r interfaces.Randomizer) (string, error) {
	if len(entropy) == 0 {
		if r == nil {
			return "", ErrRandomizerRequired
		}
		pe, err := r.GenerateBytes(addresscodec.FamilySeedLength)
		if err != nil {
			return "", err
		}
		return addresscodec.EncodeSeed(pe, alg)
	}
	// EncodeSeed validates that caller-supplied entropy is exactly FamilySeedLength bytes.
	encoded, err := addresscodec.EncodeSeed(entropy, alg)
	if err != nil {
		var lengthErr *addresscodec.EncodeLengthError
		if errors.As(err, &lengthErr) {
			return "", fmt.Errorf("%w: %w", ErrInvalidEntropyLength, err)
		}
		return "", err
	}
	return encoded, nil
}

// DeriveKeypair derives a key pair from a given seed. Returns a tuple of private key and public key.
// The seed has to be encoded using the addresscodec package. Otherwise, it returns an error.
func DeriveKeypair(seed string, validator bool) (private, public string, err error) {
	ds, alg, err := addresscodec.DecodeSeed(seed)
	if err != nil {
		return "", "", err
	}
	private, public, err = alg.DeriveKeypair(ds, validator)
	if err != nil {
		return "", "", err
	}
	signature, err := alg.Sign(verificationMessage, private)
	if err != nil {
		return "", "", err
	}
	if !alg.Validate(verificationMessage, public, signature) {
		return "", "", ErrInvalidSignature
	}
	return private, public, nil
}

// DeriveClassicAddress derives a classic address from a supported public key format.
func DeriveClassicAddress(pubKey string) (string, error) {
	accountID, err := deriveAccountID(pubKey)
	if err != nil {
		return "", err
	}
	return addresscodec.EncodeAccountIDToClassicAddress(accountID)
}

// DeriveXAddress derives an X-Address from a supported public key format, optional destination tag,
// and network flag. When tag is nil, no destination tag is encoded in the X-Address.
func DeriveXAddress(pubKey string, tag *uint32, isTestnet bool) (string, error) {
	accountID, err := deriveAccountID(pubKey)
	if err != nil {
		return "", err
	}

	var tagValue uint32
	hasTag := tag != nil
	if hasTag {
		tagValue = *tag
	}

	return addresscodec.EncodeXAddress(accountID, tagValue, hasTag, isTestnet)
}

func deriveAccountID(pubKey string) ([]byte, error) {
	alg, decoded, err := getCryptoImplementationFromKey(pubKey, publicKeyType)
	if err != nil {
		return nil, err
	}
	if _, ok := alg.(xrplcrypto.SECP256K1CryptoAlgorithm); ok {
		if _, err := secp256k1.ParsePubKey(decoded); err != nil {
			return nil, ErrInvalidPublicKeyFormat
		}
	}
	return addresscodec.Sha256RipeMD160(decoded), nil
}

// DeriveNodeAddress derives a node address from a given public key.
// The public key has to be encoded using the addresscodec package. Otherwise, it returns an error.
func DeriveNodeAddress(pubKey string, alg interfaces.NodeDerivationCryptoAlg) (string, error) {
	decoded, err := addresscodec.DecodeNodePublicKey(pubKey)
	if err != nil {
		return "", err
	}
	accountPubKey, err := alg.DerivePublicKeyFromPublicGenerator(decoded)
	if err != nil {
		return "", err
	}

	accountID := addresscodec.Sha256RipeMD160(accountPubKey)

	return addresscodec.EncodeAccountIDToClassicAddress(accountID)
}

// Sign signs a message with a given private key.
// The private key needs to satisfy a crypto algorithm implementation. Otherwise, it returns an error.
// Currently, only ED25519 and SECP256K1 are supported.
// If the message is empty, it returns an error.
func Sign(msg, privKey string) (string, error) {
	alg, _, err := getCryptoImplementationFromKey(privKey, privateKeyType)
	if err != nil {
		return "", err
	}
	return alg.Sign(msg, privKey)
}

// Validate validates a signature of a message with a given public key.
// The public key needs to satisfy a crypto algorithm implementation. Otherwise, it returns an error.
// Currently, only ED25519 and SECP256K1 are supported.
// Weak Ed25519 public keys (small-order points and non-canonical y-coordinates) return ErrInvalidPublicKeyFormat.
func Validate(msg, pubKey, sig string) (bool, error) {
	alg, decoded, err := getCryptoImplementationFromKey(pubKey, publicKeyType)
	if err != nil {
		return false, err
	}
	if xrplcrypto.IsWeakEd25519PublicKey(decoded) {
		return false, ErrInvalidPublicKeyFormat
	}
	return alg.Validate(msg, pubKey, sig), nil
}

// IsValidPublicKey reports whether key is a hex-encoded 33-byte Ed25519 (0xED)
// or compressed secp256k1 (0x02 or 0x03) public key. It checks key format only
// and does not verify that a secp256k1 key lies on the curve.
func IsValidPublicKey(key string) bool {
	if len(key) != publicKeyHexLength {
		return false
	}
	var buf [publicKeyByteLength]byte
	if _, err := hex.Decode(buf[:], []byte(key)); err != nil {
		return false
	}
	_, ok := acceptedKeyFormats[keyFormat{keyType: publicKeyType, prefix: int(buf[0]), length: len(buf)}]
	return ok
}
