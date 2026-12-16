package hash

import (
	"encoding/hex"
	"fmt"
	"maps"
	"slices"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
)

// rpcTxResponseFields lists non-serialized RPC envelope fields attached to transactions in API v1/v2
// responses (hash is already a non-serialized field in definitions.json).
var rpcTxResponseFields = []string{
	"date",
	"ledger_index",
	"inLedger",
	"validated",
	"meta",
	"metaData",
	"ctid",
	"ledger_hash",
	"close_time_iso",
	"owner_funds",
}

// rpcMetaSyntheticFields lists synthetic metadata fields injected by xrpld RPC responses
// (see xrpld SyntheticFields.cpp) that are not serialized into the transaction SHAMap.
var rpcMetaSyntheticFields = []string{
	"delivered_amount",
	"nftoken_id",
	"nftoken_ids",
	"offer_id",
	"mpt_issuance_id",
}

// rpcLedgerEntrySyntheticFields lists synthetic ledger entry fields injected by xrpld
// STLedgerEntry::getJson (see xrpld STLedgerEntry.cpp) that are not serialized into the state SHAMap.
var rpcLedgerEntrySyntheticFields = []string{
	"mpt_issuance_id",
}

func stripKeys(m map[string]any, keys []string) {
	for _, k := range keys {
		delete(m, k)
	}
}

func isAllowedTxEnvelopeField(key string) bool {
	return key == "tx_json" || key == "hash" || slices.Contains(rpcTxResponseFields, key)
}

// TxSigning computes the single-signing digest (SHA-512Half of 'STX\0' + signing fields)
// for a transaction map and returns it as an uppercase hexadecimal string.
//
// Non-signing fields such as TxnSignature and Signers are excluded automatically.
// Known RPC response envelope fields (such as date, ledger_index, validated, meta, and metaData)
// are stripped on a private copy without mutating tx; any other unknown field returns an error.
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
	stripKeys(normalizedTx, rpcTxResponseFields)
	if err := clientinternal.NormalizePaymentDeliverMax(normalizedTx); err != nil {
		return "", fmt.Errorf("normalize payment DeliverMax: %w", err)
	}

	payload, err := binarycodec.EncodeForSigningBytes(normalizedTx)
	if err != nil {
		return "", fmt.Errorf("encode transaction for signing: %w", err)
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

	tx, err := clientinternal.DecodeTransactionBytes(blobBytes)
	if err != nil {
		return "", err
	}

	if err := validateHashableTransactionForm(tx); err != nil {
		return "", err
	}

	prefix := uint32Bytes(TransactionPrefix)
	txID := sha512Half(prefix[:], blobBytes)
	return hexutil.EncodeToUpperHex(txID[:]), nil
}

// SignTx hashes a signed or pseudo-transaction.
// Known RPC response envelope fields (such as date, ledger_index, validated, meta, and metaData)
// are stripped on a private copy without mutating tx; any other unknown field returns an error.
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
	stripKeys(normalizedTx, rpcTxResponseFields)
	if err := clientinternal.NormalizePaymentDeliverMax(normalizedTx); err != nil {
		return nil, [shamapHashByteLen]byte{}, fmt.Errorf("normalize payment DeliverMax: %w", err)
	}

	if err := validateHashableTransactionForm(normalizedTx); err != nil {
		return nil, [shamapHashByteLen]byte{}, err
	}

	txBytes, err := binarycodec.EncodeBytes(normalizedTx)
	if err != nil {
		return nil, [shamapHashByteLen]byte{}, fmt.Errorf("encode transaction: %w", err)
	}

	prefix := uint32Bytes(TransactionPrefix)
	return txBytes, sha512Half(prefix[:], txBytes), nil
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
