package hash

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
)

// TxSigning computes the single-signing digest (SHA-512Half of 'STX\0' + signing fields)
// for a transaction map and returns it as an uppercase hexadecimal string.
//
// Non-signing fields such as TxnSignature and Signers are excluded automatically.
// This digest applies to secp256k1 single-signing; Ed25519 signs the unhashed prefixed
// payload returned by binarycodec.EncodeForSigning.
// To compute a signed transaction ID ('TXN\0'), use SignTx or SignTxBlob instead.
func TxSigning(tx map[string]any) (string, error) {
	encodedHex, err := binarycodec.EncodeForSigning(tx)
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
	tx, err := clientinternal.DecodeTransactionBlob(txBlob)
	if err != nil {
		return "", err
	}

	if err := validateHashableTransactionForm(tx); err != nil {
		return "", err
	}

	return encodeSignedTxBlob(txBlob)
}

// SignTx hashes a signed or pseudo-transaction.
// It returns an error if the transaction is invalid.
func SignTx(tx map[string]any) (string, error) {
	if err := validateHashableTransactionForm(tx); err != nil {
		return "", err
	}

	txBytes, err := binarycodec.EncodeBytes(tx)
	if err != nil {
		return "", err
	}

	return encodePrefixedBytes(TransactionPrefix, txBytes), nil
}

func encodeSignedTxBlob(txBlob string) (string, error) {
	if len(txBlob)%2 != 0 {
		return "", fmt.Errorf("%w: %w", ErrInvalidHex, hex.ErrLength)
	}
	payload := make([]byte, 4+hex.DecodedLen(len(txBlob)))
	binary.BigEndian.PutUint32(payload[:4], TransactionPrefix)
	if _, err := hex.Decode(payload[4:], []byte(txBlob)); err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidHex, err)
	}
	return EncodeToHashString(payload), nil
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
