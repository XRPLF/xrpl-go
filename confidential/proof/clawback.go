package proof

import (
	"encoding/hex"
	"fmt"

	"github.com/Patel-Raj11/xrpl-go/confidential/mptcrypto"
	"github.com/Patel-Raj11/xrpl-go/pkg/hexutil"
	"github.com/Patel-Raj11/xrpl-go/pkg/mptsizes"
)

// GenerateClawbackProof generates a compact sigma proof for a ConfidentialMPTClawback transaction.
// The key pair is the issuance issuer's ElGamal key pair. ciphertextHex is the holder MPToken's
// IssuerEncryptedBalance, amount is that holder's complete confidential balance, and ctxHashHex is
// the context from ClawbackContextHash. The generated proof is verified before it is returned,
// because the native generator accepts a mismatched amount or key pair without reporting an error.
// Returns 128 hex chars (64-byte proof).
func GenerateClawbackProof(privkeyHex, pubkeyHex, ctxHashHex string, amount uint64, ciphertextHex string) (string, error) {
	privBytes, err := hexutil.DecodeFixedHex(privkeyHex, mptsizes.PrivKeySize)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidPrivKey, err)
	}
	pubBytes, err := hexutil.DecodeFixedHex(pubkeyHex, mptsizes.PubKeySize)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidPubKey, err)
	}
	hashBytes, err := hexutil.DecodeFixedHex(ctxHashHex, mptsizes.HashOutputSize)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidContextHash, err)
	}
	ctBytes, err := hexutil.DecodeFixedHex(ciphertextHex, mptsizes.CiphertextSize)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidCiphertext, err)
	}

	priv := mptcrypto.PrivateKey(privBytes)
	pub := mptcrypto.PublicKey(pubBytes)
	hash := mptcrypto.ContextHash(hashBytes)
	ct := mptcrypto.Ciphertext(ctBytes)

	generatedProof, err := mptcrypto.GenerateClawbackProof(priv, pub, hash, amount, ct)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrProofGenerationFailed, err)
	}
	if err := mptcrypto.VerifyClawbackProof(generatedProof, amount, pub, ct, hash); err != nil {
		return "", fmt.Errorf("%w: generated proof verification failed: %w", ErrProofGenerationFailed, err)
	}
	return hex.EncodeToString(generatedProof[:]), nil
}

// VerifyClawbackProof verifies an equality proof for a ConfidentialMPTClawback transaction.
// pubkeyHex is the issuance issuer's ElGamal public key. ciphertextHex is the holder MPToken's
// IssuerEncryptedBalance, amount is that holder's complete confidential balance, and ctxHashHex is
// the context from ClawbackContextHash.
func VerifyClawbackProof(proofHex string, amount uint64, pubkeyHex, ciphertextHex, ctxHashHex string) error {
	proofBytes, err := hexutil.DecodeFixedHex(proofHex, mptsizes.CompactClawbackProofSize)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidProof, err)
	}
	pubBytes, err := hexutil.DecodeFixedHex(pubkeyHex, mptsizes.PubKeySize)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPubKey, err)
	}
	ctBytes, err := hexutil.DecodeFixedHex(ciphertextHex, mptsizes.CiphertextSize)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCiphertext, err)
	}
	hashBytes, err := hexutil.DecodeFixedHex(ctxHashHex, mptsizes.HashOutputSize)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidContextHash, err)
	}

	var proof [mptsizes.CompactClawbackProofSize]byte
	copy(proof[:], proofBytes)
	pub := mptcrypto.PublicKey(pubBytes)
	ct := mptcrypto.Ciphertext(ctBytes)
	hash := mptcrypto.ContextHash(hashBytes)

	if err := mptcrypto.VerifyClawbackProof(proof, amount, pub, ct, hash); err != nil {
		return fmt.Errorf("%w: %w", ErrProofVerificationFailed, err)
	}
	return nil
}
