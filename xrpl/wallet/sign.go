package wallet

import (
	"encoding/hex"
	"fmt"
	"maps"
	"reflect"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/hash"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// Sign signs a transaction offline, returning the signed transaction blob and its transaction hash.
// Account is required even for delegated transactions. A nil Delegate is ignored.
// Sign returns transaction.ErrDelegateAccountConflict if both addresses name the same account.
// Sign returns ErrSignerAccountMismatch unless the wallet matches Delegate when present,
// or Account otherwise. For a regular key, set the wallet's master address to that account.
// Sign does not check key authorization on the ledger.
// The transaction is signed using a shallow copy of tx; top-level fields on tx are not mutated,
// but callers must not mutate nested maps or slices concurrently while signing.
// It returns ErrNilTransaction for a nil map, ErrInvalidSignedTransaction for a standalone inner
// Batch transaction, ErrTransactionAlreadySigned when tx already carries a non-empty TxnSignature
// or non-nil Signers, and ErrAmountAndDeliverMaxMustBeIdentical for Payments with conflicting
// Amount and DeliverMax values (normalizing DeliverMax to Amount on the copy).
func (w *Wallet) Sign(tx transaction.FlatTransaction) (string, string, error) {
	signTx, err := prepareTransactionForSigning(tx)
	if err != nil {
		return "", "", err
	}

	field, required, err := clientinternal.Initiator(signTx)
	if err != nil {
		return "", "", err
	}
	if field == "Delegate" {
		account, _ := typecheck.ToString(signTx["Account"]) // Validated by Initiator.
		base := transaction.BaseTx{
			TransactionType: signTx.TxType(),
			Account:         types.Address(account),
			Delegate:        types.Address(required),
		}
		if _, err := base.Validate(); err != nil {
			return "", "", err
		}
	} else {
		delete(signTx, "Delegate")
	}

	signer, err := addresscodec.DecodeAddress(required)
	if err != nil {
		// Only Account reaches this point: BaseTx.Validate already rejected a malformed Delegate.
		return "", "", fmt.Errorf("%w %q: %w", transaction.ErrInvalidAccount, required, err)
	}
	walletAddress, err := addresscodec.DecodeAddress(w.ClassicAddress.String())
	if err != nil || signer.AccountID != walletAddress.AccountID {
		return "", "", fmt.Errorf("%w: wallet %q, %s %q", ErrSignerAccountMismatch, w.ClassicAddress, field, required)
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
// The transaction is signed using a shallow copy of tx; top-level fields on tx are not mutated,
// but callers must not mutate nested maps or slices concurrently while signing.
// It returns ErrNilTransaction for a nil map, ErrInvalidSignedTransaction for a standalone inner
// Batch transaction, ErrTransactionAlreadySigned when tx already carries a non-empty TxnSignature
// or non-nil Signers, and ErrAmountAndDeliverMaxMustBeIdentical for Payments with conflicting
// Amount and DeliverMax values (normalizing DeliverMax to Amount on the copy).
// It delegates to MultisignAs with w.ClassicAddress, validating and normalizing
// w.ClassicAddress as the signer account.
func (w *Wallet) Multisign(tx transaction.FlatTransaction) (string, string, error) {
	return w.MultisignAs(tx, w.ClassicAddress.String())
}

// MultisignAs signs a multisigned transaction offline on behalf of signerAccount
// (for example, when signing with a regular key). Use MultisignAs when signing
// for a different signerAccount per call without constructing a separate wallet;
// use FromSeed(seed, masterAddress) when a regular-key wallet persistently signs
// for a fixed master account.
// signerAccount may be a classic address or an untagged X-address; it is validated,
// normalized to a classic address, and rejected if it carries a tag or is the zero account.
// The transaction is signed using an internal copy with the same offline preflight
// checks as Multisign, and tx is not mutated.
func (w *Wallet) MultisignAs(tx transaction.FlatTransaction, signerAccount string) (string, string, error) {
	signTx, err := prepareTransactionForSigning(tx)
	if err != nil {
		return "", "", err
	}

	decodedSigner, err := decodeSignerAddress(signerAccount)
	if err != nil {
		return "", "", err
	}
	signerAddr := types.Address(decodedSigner.Classic)

	// For regular multisigning, SigningPubKey must be empty per XRPL protocol.
	signTx["SigningPubKey"] = ""
	encodedTx, err := binarycodec.EncodeForMultisigning(signTx, signerAddr.String())
	if err != nil {
		return "", "", err
	}

	txHash, err := w.computeSignature(encodedTx)
	if err != nil {
		return "", "", err
	}

	signer := types.Signer{
		SignerData: types.SignerData{
			Account:       signerAddr,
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
func prepareTransactionForSigning(tx transaction.FlatTransaction) (transaction.FlatTransaction, error) {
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
