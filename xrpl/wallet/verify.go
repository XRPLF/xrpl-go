package wallet

import (
	"encoding/hex"
	"fmt"
	"strings"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
)

// VerifySignature verifies the top-level cryptographic signature on a hex-encoded
// single-signed transaction blob using the transaction's embedded SigningPubKey.
// A true result covers only the top-level account signature; it does not check
// whether the signing key is authorized on the ledger or verify sponsor,
// counterparty, or Batch authorization signatures.
// It returns ErrEmptyTransactionBlob if txBlob is empty, ErrMissingTxnSignature
// if TxnSignature is absent or empty, ErrMissingSigningPubKey if SigningPubKey
// is absent or empty, ErrInvalidSignedTransaction if Signers is malformed or
// present alongside TxnSignature, or the transaction carries TfInnerBatchTxn,
// and keypairs.ErrInvalidPublicKeyFormat if the embedded SigningPubKey is malformed.
func VerifySignature(txBlob string) (bool, error) {
	return verifySingleSigned(txBlob, nil)
}

// VerifyTransaction verifies the top-level cryptographic signature on a hex-encoded
// single-signed transaction blob offline against this wallet's PublicKey.
// It requires the transaction's embedded SigningPubKey to match w.PublicKey
// (case-insensitively) and verifies the signature with w.PublicKey, matching
// xrpld's STTx::checkSingleSign (unlike xrpl.js's Wallet.verifyTransaction,
// which does not require SigningPubKey to match the wallet's public key).
// A true result covers only the top-level account signature; it does not check
// ledger authorization or sponsor, counterparty, or Batch signatures.
// It returns ErrEmptyTransactionBlob if txBlob is empty, ErrMissingTxnSignature
// if TxnSignature is absent or empty, ErrMissingSigningPubKey if SigningPubKey
// is absent or empty, ErrInvalidSignedTransaction if Signers is malformed or
// present alongside TxnSignature, or the transaction carries TfInnerBatchTxn,
// and keypairs.ErrInvalidPublicKeyFormat if w.PublicKey is empty or malformed.
func (w *Wallet) VerifyTransaction(txBlob string) (bool, error) {
	return verifySingleSigned(txBlob, &w.PublicKey)
}

func verifySingleSigned(txBlob string, expectedPubKey *string) (bool, error) {
	if txBlob == "" {
		return false, ErrEmptyTransactionBlob
	}

	tx, err := clientinternal.DecodeTransactionBlob(txBlob)
	if err != nil {
		return false, fmt.Errorf("decode transaction blob: %w", err)
	}

	if _, hasSigners := tx["Signers"]; hasSigners || clientinternal.IsInnerBatchTransaction(tx) {
		if _, err := clientinternal.InspectSignedTransaction(tx, false); err != nil {
			return false, err
		}
	}

	sig, _ := tx["TxnSignature"].(string)
	if sig == "" {
		return false, ErrMissingTxnSignature
	}
	pubKey, _ := tx["SigningPubKey"].(string)
	if pubKey == "" {
		return false, ErrMissingSigningPubKey
	}

	verifyKey := pubKey
	if expectedPubKey != nil {
		if !keypairs.IsValidPublicKey(*expectedPubKey) {
			return false, keypairs.ErrInvalidPublicKeyFormat
		}
		if !strings.EqualFold(pubKey, *expectedPubKey) {
			return false, nil
		}
		verifyKey = *expectedPubKey
	}

	payloadHex, err := binarycodec.EncodeForSigning(tx)
	if err != nil {
		return false, fmt.Errorf("encode transaction for signing: %w", err)
	}

	payloadBytes, err := hex.DecodeString(payloadHex)
	if err != nil {
		return false, fmt.Errorf("decode signing payload: %w", err)
	}

	return keypairs.Validate(string(payloadBytes), verifyKey, sig)
}
