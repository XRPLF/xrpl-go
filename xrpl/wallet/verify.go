package wallet

import (
	"encoding/hex"
	"strings"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
)

type singleSignedTx struct {
	tx     map[string]any
	pubKey string
	sig    string
}

func (s singleSignedTx) verifyWith(pubKey string) (bool, error) {
	payloadHex, err := binarycodec.EncodeForSigning(s.tx)
	if err != nil {
		return false, err
	}

	payloadBytes, err := hex.DecodeString(payloadHex)
	if err != nil {
		return false, err
	}

	return keypairs.Validate(string(payloadBytes), pubKey, s.sig)
}

// VerifySignature verifies the top-level cryptographic signature on a hex-encoded
// single-signed transaction blob using the transaction's embedded SigningPubKey.
// A true result covers only the top-level account signature; it does not check
// whether the signing key is authorized on the ledger or verify sponsor,
// counterparty, or Batch authorization signatures.
// It returns ErrMissingTxnSignature if TxnSignature is absent or empty,
// ErrMissingSigningPubKey if SigningPubKey is absent or empty, and
// ErrInvalidSignedTransaction if Signers is present alongside TxnSignature or
// the transaction carries TfInnerBatchTxn.
func VerifySignature(txBlob string) (bool, error) {
	s, err := decodeSingleSignedTransactionBlob(txBlob)
	if err != nil {
		return false, err
	}

	return s.verifyWith(s.pubKey)
}

// VerifyTransaction verifies the top-level cryptographic signature on a hex-encoded
// single-signed transaction blob offline against this wallet's PublicKey.
// It requires the transaction's embedded SigningPubKey to match w.PublicKey
// (case-insensitively) and verifies the signature with w.PublicKey, matching
// xrpld's single-signing rules. A true result covers only the top-level account
// signature; it does not check ledger authorization or sponsor, counterparty, or
// Batch signatures.
// It returns ErrMissingTxnSignature if TxnSignature is absent or empty,
// ErrMissingSigningPubKey if SigningPubKey is absent or empty,
// ErrInvalidSignedTransaction if Signers is present alongside TxnSignature or
// the transaction carries TfInnerBatchTxn, and keypairs.ErrInvalidPublicKeyFormat
// if w.PublicKey is empty or malformed.
func (w *Wallet) VerifyTransaction(txBlob string) (bool, error) {
	s, err := decodeSingleSignedTransactionBlob(txBlob)
	if err != nil {
		return false, err
	}

	if _, err := keypairs.DeriveClassicAddress(w.PublicKey); err != nil {
		return false, err
	}

	if !strings.EqualFold(s.pubKey, w.PublicKey) {
		return false, nil
	}

	return s.verifyWith(w.PublicKey)
}

func decodeSingleSignedTransactionBlob(txBlob string) (singleSignedTx, error) {
	decoded, err := clientinternal.DecodeTransactionBlob(txBlob)
	if err != nil {
		return singleSignedTx{}, err
	}

	fields, err := clientinternal.InspectSingleSignedTransaction(decoded)
	if err != nil {
		return singleSignedTx{}, err
	}
	if fields.TxnSignature == "" {
		return singleSignedTx{}, ErrMissingTxnSignature
	}
	if fields.SigningPubKey == "" {
		return singleSignedTx{}, ErrMissingSigningPubKey
	}

	return singleSignedTx{
		tx:     decoded,
		pubKey: fields.SigningPubKey,
		sig:    fields.TxnSignature,
	}, nil
}
