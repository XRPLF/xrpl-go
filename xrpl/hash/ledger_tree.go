package hash

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"strconv"
	"strings"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/serdes"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
)

const ledgerHeaderLen = 4 + 4 + 8 + 32 + 32 + 32 + 4 + 4 + 1 + 1

// LedgerIndex represents a ledger sequence number in a ledger header.
// UnmarshalJSON accepts either a JSON integer (API v2) or a quoted decimal string (API v1).
type LedgerIndex uint32

// UnmarshalJSON decodes a LedgerIndex from either a JSON integer or a quoted decimal string.
func (l *LedgerIndex) UnmarshalJSON(data []byte) error {
	if l == nil {
		return fmt.Errorf("%w: ledger_index: nil receiver", ErrInvalidLedgerHeader)
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return fmt.Errorf("%w: ledger_index: empty value", ErrInvalidLedgerHeader)
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return fmt.Errorf("%w: ledger_index: null value", ErrInvalidLedgerHeader)
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("%w: ledger_index: %w", ErrInvalidLedgerHeader, err)
		}
		n, err := strconv.ParseUint(s, 10, 32)
		if err != nil {
			return fmt.Errorf("%w: ledger_index: %w", ErrInvalidLedgerHeader, err)
		}
		*l = LedgerIndex(n)
		return nil
	}
	var n uint32
	if err := json.Unmarshal(trimmed, &n); err != nil {
		return fmt.Errorf("%w: ledger_index: %w", ErrInvalidLedgerHeader, err)
	}
	*l = LedgerIndex(n)
	return nil
}

// LedgerHeaderData holds the header fields needed to compute a ledger hash.
type LedgerHeaderData struct {
	LedgerIndex         LedgerIndex `json:"ledger_index"`
	TotalCoins          string      `json:"total_coins"`
	ParentHash          string      `json:"parent_hash"`
	TransactionHash     string      `json:"transaction_hash"`
	AccountHash         string      `json:"account_hash"`
	ParentCloseTime     uint32      `json:"parent_close_time"`
	CloseTime           uint32      `json:"close_time"`
	CloseTimeResolution uint8       `json:"close_time_resolution"`
	CloseFlags          uint8       `json:"close_flags"`
}

// LedgerData holds ledger header fields along with expanded transaction and account state entries.
// For non-expanded ledger responses whose transactions or accountState arrays contain hash strings,
// unmarshal into LedgerHeaderData and call LedgerHeader instead.
type LedgerData struct {
	LedgerHeaderData
	Transactions []map[string]any `json:"transactions,omitzero"`
	AccountState []map[string]any `json:"accountState,omitzero"`
}

// LedgerHeader computes the SHA-512Half hash of a ledger header prefixed with LedgerPrefix ('LWR\0').
func LedgerHeader(header LedgerHeaderData) (string, error) {
	if header.LedgerIndex == 0 {
		return "", fmt.Errorf("%w: ledger_index must be non-zero", ErrInvalidLedgerHeader)
	}
	if header.CloseTimeResolution == 0 {
		return "", fmt.Errorf("%w: close_time_resolution must be non-zero", ErrInvalidLedgerHeader)
	}

	totalCoins, err := strconv.ParseUint(header.TotalCoins, 10, 64)
	if err != nil {
		return "", fmt.Errorf("%w: total_coins: %w", ErrInvalidLedgerHeader, err)
	}

	parentHash, err := hexutil.DecodeFixedHex(header.ParentHash, shamapHashByteLen)
	if err != nil {
		return "", fmt.Errorf("%w: parent_hash: %w", ErrInvalidLedgerHeader, err)
	}

	txHash, err := hexutil.DecodeFixedHex(header.TransactionHash, shamapHashByteLen)
	if err != nil {
		return "", fmt.Errorf("%w: transaction_hash: %w", ErrInvalidLedgerHeader, err)
	}

	accountHash, err := hexutil.DecodeFixedHex(header.AccountHash, shamapHashByteLen)
	if err != nil {
		return "", fmt.Errorf("%w: account_hash: %w", ErrInvalidLedgerHeader, err)
	}

	buf := make([]byte, ledgerHeaderLen)
	offset := 0

	binary.BigEndian.PutUint32(buf[offset:offset+4], LedgerPrefix)
	offset += 4

	binary.BigEndian.PutUint32(buf[offset:offset+4], uint32(header.LedgerIndex))
	offset += 4

	binary.BigEndian.PutUint64(buf[offset:offset+8], totalCoins)
	offset += 8

	offset += copy(buf[offset:], parentHash)
	offset += copy(buf[offset:], txHash)
	offset += copy(buf[offset:], accountHash)

	binary.BigEndian.PutUint32(buf[offset:offset+4], header.ParentCloseTime)
	offset += 4

	binary.BigEndian.PutUint32(buf[offset:offset+4], header.CloseTime)
	offset += 4

	buf[offset] = header.CloseTimeResolution
	offset++

	buf[offset] = header.CloseFlags

	return EncodeToHashString(buf), nil
}

// TxTree computes the root hash of the SHAMap containing all transactions and their metadata.
// Each transaction map must include its metadata object under "metaData" (API v1) or "meta" (API v2).
// For API v2 Payment transactions carrying DeliverMax without Amount, DeliverMax is normalized to Amount
// on a private copy before binary encoding without mutating the caller's map.
// TxTree hashes the supplied transaction and metadata maps as provided and does not perform full
// schema validation; compare against a trusted ledger header via Ledger.
func TxTree(transactions []map[string]any) (string, error) {
	tree := newSHAMap(TransactionNodePrefix)

	for i, txJSON := range transactions {
		txBody := txJSON
		if nested, ok := txJSON["tx_json"].(map[string]any); ok {
			txBody = nested
		}

		encodedBody := maps.Clone(txBody)
		if err := clientinternal.NormalizePaymentDeliverMax(encodedBody); err != nil {
			return "", fmt.Errorf("transactions[%d]: failed to normalize transaction: %w", i, err)
		}

		if err := validateHashableTransactionForm(encodedBody); err != nil {
			return "", fmt.Errorf("transactions[%d]: failed to hash signed transaction: %w", i, err)
		}

		txBytes, err := binarycodec.EncodeBytes(encodedBody)
		if err != nil {
			return "", fmt.Errorf("transactions[%d]: failed to encode transaction: %w", i, err)
		}

		metaObj, err := extractTxMetadata(txJSON)
		if err != nil {
			return "", fmt.Errorf("transactions[%d]: %w", i, err)
		}

		metaBytes, err := binarycodec.EncodeBytes(metaObj)
		if err != nil {
			return "", fmt.Errorf("transactions[%d]: failed to encode transaction metadata: %w", i, err)
		}

		txHash := encodePrefixedBytes(TransactionPrefix, txBytes)

		txLenPrefix, err := encodeLengthPrefix(len(txBytes))
		if err != nil {
			return "", fmt.Errorf("transactions[%d] (%s): %w", i, txHash, err)
		}
		metaLenPrefix, err := encodeLengthPrefix(len(metaBytes))
		if err != nil {
			return "", fmt.Errorf("transactions[%d] (%s): %w", i, txHash, err)
		}

		if err := tree.addItem(txHash, txLenPrefix, txBytes, metaLenPrefix, metaBytes); err != nil {
			return "", fmt.Errorf("transactions[%d] (%s): %w", i, txHash, err)
		}
	}

	return tree.hash(), nil
}

// StateTree computes the root hash of the SHAMap containing all ledger state entries.
// Each entry must include its 64-character hexadecimal "index" field.
// StateTree hashes the supplied entry maps as provided and does not perform full schema validation;
// compare against a trusted ledger header via Ledger.
func StateTree(entries []map[string]any) (string, error) {
	tree := newSHAMap(LeafNodePrefix)

	for i, entry := range entries {
		index, ok := typecheck.ToString(entry["index"])
		if !ok || index == "" {
			return "", fmt.Errorf("accountState[%d]: %w", i, ErrMissingLedgerEntryIndex)
		}

		entryBytes, err := binarycodec.EncodeBytes(entry)
		if err != nil {
			return "", fmt.Errorf("accountState[%d] (%s): failed to encode ledger entry: %w", i, index, err)
		}

		if err := tree.addItem(index, entryBytes); err != nil {
			return "", fmt.Errorf("accountState[%d] (%s): %w", i, index, err)
		}
	}

	return tree.hash(), nil
}

// Ledger recomputes and verifies the transaction and state tree hashes against the header
// before hashing and returning the ledger header hash.
// To hash a ledger header without expanded trees, call LedgerHeader instead.
func Ledger(ledger LedgerData) (string, error) {
	if ledger.Transactions == nil {
		return "", ErrMissingTransactions
	}
	computedTxHash, err := TxTree(ledger.Transactions)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(ledger.TransactionHash, computedTxHash) {
		return "", fmt.Errorf("%w: header=%s computed=%s", ErrTransactionHashMismatch, ledger.TransactionHash, computedTxHash)
	}

	if ledger.AccountState == nil {
		return "", ErrMissingAccountState
	}
	computedStateHash, err := StateTree(ledger.AccountState)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(ledger.AccountHash, computedStateHash) {
		return "", fmt.Errorf("%w: header=%s computed=%s", ErrStateHashMismatch, ledger.AccountHash, computedStateHash)
	}

	return LedgerHeader(ledger.LedgerHeaderData)
}

func extractTxMetadata(txJSON map[string]any) (map[string]any, error) {
	for _, key := range []string{"metaData", "meta"} {
		raw, exists := txJSON[key]
		if !exists || raw == nil {
			continue
		}
		metaMap, ok := raw.(map[string]any)
		if !ok {
			return nil, ErrInvalidTransactionMetadata
		}
		if metaMap == nil {
			continue
		}
		return metaMap, nil
	}
	return nil, ErrMissingTransactionMetadata
}

func encodeLengthPrefix(length int) ([]byte, error) {
	prefix, err := serdes.EncodeVariableLength(length)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrVariableLengthOverflow, err)
	}
	return prefix, nil
}
