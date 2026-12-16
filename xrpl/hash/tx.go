package hash

import (
	"encoding/hex"
	"fmt"
	"maps"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
)

// TxSigning computes the single-signing digest (SHA-512Half of 'STX\0' + signing fields)
// for a transaction map and returns it as an uppercase hexadecimal string.
//
// Non-signing fields such as TxnSignature and Signers are excluded automatically.
// For API v2 Payment transactions carrying DeliverMax, DeliverMax is normalized to Amount
// on a private copy without mutating tx.
// This digest applies to secp256k1 single-signing; Ed25519 signs the unhashed prefixed
// payload returned by binarycodec.EncodeForSigning.
// To compute a signed transaction ID ('TXN\0'), use SignTx or SignTxBlob instead.
func TxSigning(tx map[string]any) (string, error) {
	if tx == nil {
		return "", ErrNilTransaction
	}
	normalizedTx := maps.Clone(tx)
	if err := clientinternal.NormalizePaymentDeliverMax(normalizedTx); err != nil {
		return "", err
	}

	payload, err := binarycodec.EncodeForSigningBytes(normalizedTx)
	if err != nil {
		return "", err
	}
	return EncodeToHashString(payload), nil
}

// SignTxBlob hashes a signed or pseudo-transaction blob.
// It returns an error if the transaction blob is invalid.
func SignTxBlob(txBlob string) (string, error) {
	if txBlob == "" {
		return "", fmt.Errorf("%w: empty transaction blob", ErrInvalidHex)
	}
	blobBytes, err := hex.DecodeString(txBlob)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidHex, err)
	}

	tx, err := clientinternal.DecodeTransactionBlob(txBlob)
	if err != nil {
		return "", err
	}

	if err := validateHashableTransactionForm(tx); err != nil {
		return "", err
	}

	txID := sha512HalfPrefixed(TransactionPrefix, blobBytes)
	return hexutil.EncodeToUpperHex(txID[:]), nil
}

// SignTx hashes a signed or pseudo-transaction.
// For API v2 Payment transactions carrying DeliverMax, DeliverMax is normalized to Amount
// on a private copy without mutating tx.
// It returns an error if the transaction is invalid.
func SignTx(tx map[string]any) (string, error) {
	_, txID, err := encodeHashableTx(tx)
	if err != nil {
		return "", err
	}

	return hexutil.EncodeToUpperHex(txID[:]), nil
}

func encodeHashableTx(tx map[string]any) ([]byte, [shamapHashByteLen]byte, error) {
	normalizedTx := maps.Clone(tx)
	if err := clientinternal.NormalizePaymentDeliverMax(normalizedTx); err != nil {
		return nil, [shamapHashByteLen]byte{}, err
	}

	if err := validateHashableTransactionForm(normalizedTx); err != nil {
		return nil, [shamapHashByteLen]byte{}, err
	}

	txBytes, err := binarycodec.EncodeBytes(normalizedTx)
	if err != nil {
		return nil, [shamapHashByteLen]byte{}, err
	}

	return txBytes, sha512HalfPrefixed(TransactionPrefix, txBytes), nil
}

func validateHashableTransactionForm(tx map[string]any) error {
	txType, ok := definitions.Get().TransactionTypeName(tx["TransactionType"])
	if ok && transaction.IsPseudoTransactionType(transaction.TxType(txType)) {
		if signingPubKey, present := tx["SigningPubKey"]; present {
			value, isString := signingPubKey.(string)
			if !isString || value != "" {
				return ErrInvalidSignedTransaction
			}
		}
		if _, present := tx["TxnSignature"]; present {
			return ErrInvalidSignedTransaction
		}
		if _, present := tx["Signers"]; present {
			return ErrInvalidSignedTransaction
		}
		return nil
	}

	// Allow the canonical unsigned form used by inner Batch transactions.
	signingType, err := clientinternal.InspectSignedTransaction(tx, true)
	if err != nil {
		return err
	}
	if signingType == clientinternal.UnsignedTransaction {
		return ErrNonSignedTransaction
	}
	return nil
}
