package wallet

import (
	"fmt"
	"maps"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl"
	"github.com/XRPLF/xrpl-go/xrpl/hash"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
)

// SignLoanSetByCounterpartyOptions configures how the counterparty signs a LoanSet transaction.
type SignLoanSetByCounterpartyOptions struct {
	// Multisign indicates the wallet should sign as a multisig account.
	Multisign bool
	// MultisignAccount is the address to sign as (overrides wallet.ClassicAddress when set).
	MultisignAccount string
}

// SignLoanSetByCounterparty signs a LoanSet transaction as the counterparty/borrower.
// The transaction must already carry a structurally complete first-party signature
// (single-signed or multisigned); cryptographic validity and ledger authorization
// remain enforced by rippled.
// CounterpartySignature must be absent or nil before signing; delete any empty or
// partial simulation placeholder (delete(tx, "CounterpartySignature")) first.
// The result is stored in CounterpartySignature on the transaction map.
// Requires fixCleanup3_4_0 on the target network. For networks without this amendment,
// use a previous library release that signs with the legacy transaction prefix.
func SignLoanSetByCounterparty(
	w Wallet,
	tx *transaction.FlatTransaction,
	opts *SignLoanSetByCounterpartyOptions,
) (txBlob string, txHash string, err error) {
	if tx == nil || *tx == nil {
		return "", "", ErrNilTransaction
	}

	if tx.TxType() != transaction.LoanSetTx {
		return "", "", ErrTxMustBeLoanSet
	}

	if cs, ok := (*tx)["CounterpartySignature"]; ok && cs != nil {
		return "", "", ErrCounterpartyAlreadySigned
	}

	if err := requireFirstPartySigned(*tx); err != nil {
		return "", "", err
	}

	multisign, counterpartyAddr := resolveMultisignOpts(w.ClassicAddress.String(), opts)

	sig, err := encodeAndSign(&w, *tx, multisign, counterpartyAddr)
	if err != nil {
		return "", "", err
	}

	var counterpartySignatureMap map[string]any
	if multisign {
		counterpartySignatureMap = map[string]any{
			"Signers": []any{
				map[string]any{
					"Signer": map[string]any{
						"Account":       counterpartyAddr,
						"SigningPubKey": w.PublicKey,
						"TxnSignature":  sig,
					},
				},
			},
		}
	} else {
		counterpartySignatureMap = map[string]any{
			"SigningPubKey": w.PublicKey,
			"TxnSignature":  sig,
		}
	}
	(*tx)["CounterpartySignature"] = counterpartySignatureMap

	txBlob, err = binarycodec.Encode(*tx)
	if err != nil {
		return "", "", err
	}

	txHash, err = hash.SignTxBlob(txBlob)
	if err != nil {
		return "", "", err
	}

	return txBlob, txHash, nil
}

// SignLoanSetByCounterpartyBlob decodes a hex-encoded transaction blob and signs it as the counterparty.
// This is a convenience wrapper around SignLoanSetByCounterparty for callers that have a serialized blob
// rather than a FlatTransaction. Requires fixCleanup3_4_0, as does SignLoanSetByCounterparty.
func SignLoanSetByCounterpartyBlob(
	w Wallet,
	blob string,
	opts *SignLoanSetByCounterpartyOptions,
) (tx transaction.FlatTransaction, txBlob string, txHash string, err error) {
	decoded, err := binarycodec.Decode(blob)
	if err != nil {
		return nil, "", "", err
	}
	tx = transaction.FlatTransaction(decoded)
	txBlob, txHash, err = SignLoanSetByCounterparty(w, &tx, opts)
	if err != nil {
		return nil, "", "", err
	}
	return tx, txBlob, txHash, nil
}

// CombineLoanSetCounterpartySigners merges counterparty multisig transactions into a single transaction blob.
// All transactions must represent the same transaction (excluding CounterpartySignature.Signers)
// and carry a structurally complete first-party signature and multisigned CounterpartySignature.
// Cryptographic signature validity and ledger authorization remain enforced by rippled.
func CombineLoanSetCounterpartySigners(transactions []transaction.FlatTransaction) (transaction.FlatTransaction, string, error) {
	if len(transactions) == 0 {
		return nil, "", ErrNoTransactionsToSign
	}

	// Validate and extract CounterpartySignature.Signers from each tx.
	allSigners := make([]any, 0, len(transactions))
	for i, tx := range transactions {
		if tx == nil {
			return nil, "", fmt.Errorf("transaction %d: %w", i, ErrNilTransaction)
		}
		if tx.TxType() != transaction.LoanSetTx {
			return nil, "", fmt.Errorf("transaction %d: %w", i, ErrTxMustBeLoanSet)
		}
		signers, err := clientinternal.ExtractMultisignedCounterpartySigners(tx)
		if err != nil {
			return nil, "", fmt.Errorf("transaction %d: %w: %w", i, ErrTxMustIncludeCounterpartySigners, err)
		}
		if err := requireFirstPartySigned(tx); err != nil {
			return nil, "", fmt.Errorf("transaction %d: %w", i, err)
		}
		allSigners = append(allSigners, signers...)
	}

	if err := assertTransactionsEqual(transactions); err != nil {
		return nil, "", err
	}

	// Sort signers ascending by decoded account ID bytes.
	if err := xrpl.SortSigners(allSigners); err != nil {
		return nil, "", err
	}

	// Enforce canonical signer list bounds, uniqueness, and strict ascending order.
	if err := clientinternal.ValidateSigners(allSigners); err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrTxMustIncludeCounterpartySigners, err)
	}

	// Create a new transaction with all signers.
	combined := maps.Clone(transactions[0]) //nolint:gosec // G602: len(transactions) > 0 is checked at entry
	combined["CounterpartySignature"] = map[string]any{"Signers": allSigners}

	encoded, err := binarycodec.Encode(combined)
	if err != nil {
		return nil, "", err
	}

	return combined, encoded, nil
}

// CombineLoanSetCounterpartySignersBlob decodes hex-encoded transaction blobs and combines
// their counterparty signers. This is a convenience wrapper around CombineLoanSetCounterpartySigners
// for callers that have serialized blobs rather than FlatTransactions.
func CombineLoanSetCounterpartySignersBlob(blobs []string) (transaction.FlatTransaction, string, error) {
	if len(blobs) == 0 {
		return nil, "", ErrNoTransactionsToSign
	}

	transactions := make([]transaction.FlatTransaction, len(blobs))
	for i, blob := range blobs {
		decoded, err := binarycodec.Decode(blob)
		if err != nil {
			return nil, "", err
		}
		transactions[i] = transaction.FlatTransaction(decoded)
	}

	return CombineLoanSetCounterpartySigners(transactions)
}

// encodeAndSign encodes tx for signing (multisig or single) and returns the hex signature.
func encodeAndSign(w *Wallet, tx transaction.FlatTransaction, multisign bool, addr string) (string, error) {
	var encoded string
	var err error
	if multisign {
		encoded, err = binarycodec.EncodeForMultisigningCounterparty(tx, addr)
	} else {
		encoded, err = binarycodec.EncodeForSigningCounterparty(tx)
	}
	if err != nil {
		return "", err
	}
	return w.computeSignature(encoded)
}

// resolveMultisignOpts returns the multisign flag and the counterparty address from opts.
func resolveMultisignOpts(defaultAddr string, opts *SignLoanSetByCounterpartyOptions) (bool, string) {
	if opts != nil {
		if opts.MultisignAccount != "" {
			return true, opts.MultisignAccount
		}
		if opts.Multisign {
			return true, defaultAddr
		}
	}
	return false, defaultAddr
}

// assertTransactionsEqual returns an error if any transaction in the slice differs from the first,
// ignoring CounterpartySignature.Signers.
func assertTransactionsEqual(transactions []transaction.FlatTransaction) error {
	var referenceBlob string
	for i, tx := range transactions {
		encoded, err := binarycodec.Encode(txWithoutCounterpartySigners(tx))
		if err != nil {
			return err
		}
		if i == 0 {
			referenceBlob = encoded
		} else if encoded != referenceBlob {
			return ErrLoanSetTxNotEqual
		}
	}
	return nil
}

// txWithoutCounterpartySigners returns a shallow copy of tx with CounterpartySignature.Signers removed.
// Used for equality comparison across blobs.
func txWithoutCounterpartySigners(tx transaction.FlatTransaction) transaction.FlatTransaction {
	txCopy := make(transaction.FlatTransaction, len(tx))
	maps.Copy(txCopy, tx)

	cs, ok := tx["CounterpartySignature"].(map[string]any)
	if !ok {
		return txCopy
	}

	// Shallow-copy the CounterpartySignature map and delete Signers.
	csCopy := make(map[string]any, len(cs))
	maps.Copy(csCopy, cs)
	delete(csCopy, "Signers")
	txCopy["CounterpartySignature"] = csCopy

	return txCopy
}

// requireFirstPartySigned enforces the library's first-party-signs-first policy
// (matching xrpl.js and xrpl-py). Although rippled checks TxnSignature and
// CounterpartySignature independently, top-level SigningPubKey is a signing
// field (isSigningField: true), so letting the counterparty sign before the
// first party sets SigningPubKey would silently invalidate CounterpartySignature
// once the first party signs.
func requireFirstPartySigned(tx transaction.FlatTransaction) error {
	form, err := clientinternal.InspectSignedTransaction(tx, false)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrBrokerMustSignFirst, err)
	}
	if form != clientinternal.SingleSignedTransaction && form != clientinternal.MultiSignedTransaction {
		return ErrBrokerMustSignFirst
	}
	return nil
}
