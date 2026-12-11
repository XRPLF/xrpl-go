package wallet

import (
	"encoding/hex"
	"fmt"
	"maps"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/hash"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// Sign signs a transaction offline, returning the signed transaction blob and its transaction hash.
// The transaction is signed using an internal copy and the provided map is not mutated.
// It rejects standalone inner Batch transactions, transactions that already carry a non-empty TxnSignature or non-nil Signers,
// and Payments with conflicting Amount and DeliverMax values (normalizing DeliverMax to Amount on the copy).
// TODO: Refactor to accept a `Transaction` object instead of a map.
func (w *Wallet) Sign(tx transaction.FlatTransaction) (string, string, error) {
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

// Multisign signs a multisigned transaction offline, returning the signed transaction blob and its transaction hash.
// The transaction is signed using an internal copy and the provided map is not mutated.
// It rejects standalone inner Batch transactions, transactions that already carry a non-empty TxnSignature or non-nil Signers,
// and Payments with conflicting Amount and DeliverMax values (normalizing DeliverMax to Amount on the copy).
func (w *Wallet) Multisign(tx transaction.FlatTransaction) (string, string, error) {
	signTx, err := prepareTransactionForSigning(tx)
	if err != nil {
		return "", "", err
	}

	return w.signMultisigned(signTx, w.ClassicAddress)
}

// MultisignAs signs a multisigned transaction offline on behalf of signerAccount
// (for example, when signing with a regular key).
// signerAccount may be a classic address or an untagged X-address; it is validated,
// normalized to a classic address, and rejected if it carries a tag or is the zero account.
// The transaction is signed using an internal copy with the same offline preflight
// checks as Multisign, and tx is not mutated.
func (w *Wallet) MultisignAs(tx transaction.FlatTransaction, signerAccount string) (string, string, error) {
	signTx, err := prepareTransactionForSigning(tx)
	if err != nil {
		return "", "", err
	}

	signer, err := decodeSignerAddress(signerAccount)
	if err != nil {
		return "", "", err
	}

	return w.signMultisigned(signTx, types.Address(signer.Classic))
}

func (w *Wallet) signMultisigned(signTx transaction.FlatTransaction, signerAccount types.Address) (string, string, error) {
	// For regular multisigning, SigningPubKey must be empty per XRPL protocol.
	signTx["SigningPubKey"] = ""
	encodedTx, err := binarycodec.EncodeForMultisigning(signTx, signerAccount.String())
	if err != nil {
		return "", "", err
	}

	txHash, err := w.computeSignature(encodedTx)
	if err != nil {
		return "", "", err
	}

	signer := types.Signer{
		SignerData: types.SignerData{
			Account:       signerAccount,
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
// Signers are stripped on the clone (matching xrpl.js). For Payments with
// DeliverMax, it normalizes DeliverMax to Amount on the returned copy without
// mutating tx.
func prepareTransactionForSigning(tx transaction.FlatTransaction) (transaction.FlatTransaction, error) {
	if tx == nil {
		return nil, ErrNilTransaction
	}

	signTx := maps.Clone(tx)

	if sig, present := signTx["TxnSignature"]; present {
		if sig == nil {
			delete(signTx, "TxnSignature")
		} else if s, ok := typecheck.ToString(sig); ok && s == "" {
			delete(signTx, "TxnSignature")
		}
	}
	if signers, present := signTx["Signers"]; present && signers == nil {
		delete(signTx, "Signers")
	}

	_, hasSignature := signTx["TxnSignature"]
	_, hasSigners := signTx["Signers"]
	if !hasSignature && !hasSigners {
		// SigningPubKey alone is not a signature; Sign and Multisign overwrite it on the clone.
		delete(signTx, "SigningPubKey")
	}

	form, err := clientinternal.InspectSignedTransaction(signTx, false)
	if err != nil {
		if hasSignature || hasSigners {
			return nil, fmt.Errorf("%w: %w", ErrTransactionAlreadySigned, err)
		}
		return nil, err
	}
	if form != clientinternal.UnsignedTransaction {
		return nil, ErrTransactionAlreadySigned
	}

	if isPaymentTransaction(signTx) {
		if err := clientinternal.NormalizeDeliverMax(signTx); err != nil {
			return nil, err
		}
	}

	return signTx, nil
}

// isPaymentTransaction reports whether tx represents a Payment transaction in
// either string form ("Payment") or any numeric zero form accepted for
// TransactionType by binary-codec's UInt16 encoder.
func isPaymentTransaction(tx transaction.FlatTransaction) bool {
	if tx.TxType() == transaction.PaymentTx {
		return true
	}
	switch v := tx["TransactionType"].(type) {
	case int:
		return v == 0
	case int64:
		return v == 0
	case uint16:
		return v == 0
	case uint32:
		return v == 0
	case float64:
		return v == 0
	default:
		return false
	}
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
