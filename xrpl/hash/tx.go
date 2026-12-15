package hash

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"maps"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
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
	normalizedTx := maps.Clone(tx)
	if err := clientinternal.NormalizePaymentDeliverMax(normalizedTx); err != nil {
		return "", err
	}

	encodedHex, err := binarycodec.EncodeForSigning(normalizedTx)
	if err != nil {
		return "", err
	}
	payload, err := hex.DecodeString(encodedHex)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidHex, err)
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

	return encodePrefixedBytes(TransactionPrefix, blobBytes), nil
}

// SignTx hashes a signed or pseudo-transaction.
// For API v2 Payment transactions carrying DeliverMax, DeliverMax is normalized to Amount
// on a private copy without mutating tx.
// It returns an error if the transaction is invalid.
func SignTx(tx map[string]any) (string, error) {
	normalizedTx := maps.Clone(tx)
	if err := clientinternal.NormalizePaymentDeliverMax(normalizedTx); err != nil {
		return "", err
	}

	if err := validateHashableTransactionForm(normalizedTx); err != nil {
		return "", err
	}

	txBytes, err := binarycodec.EncodeBytes(normalizedTx)
	if err != nil {
		return "", err
	}

	return encodePrefixedBytes(TransactionPrefix, txBytes), nil
}

func encodePrefixedBytes(prefix uint32, blobBytes []byte) string {
	payload := make([]byte, 4+len(blobBytes))
	binary.BigEndian.PutUint32(payload[:4], prefix)
	copy(payload[4:], blobBytes)

	return EncodeToHashString(payload)
}

func validateHashableTransactionForm(tx map[string]any) error {
	txType, ok := typecheck.ToString(tx["TransactionType"])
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
