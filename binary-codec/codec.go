// Package binarycodec provides encoding and decoding functionality for XRPL binary format.
package binarycodec

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"

	"github.com/XRPLF/xrpl-go/binary-codec/serdes"
	"github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
)

const (
	counterpartySigPrefix      = "43505400"
	counterpartyMultiSigPrefix = "43504D00"
	sponsorSigPrefix           = "53504E00"
	sponsorMultiSigPrefix      = "53504D00"
	txMultiSigPrefix           = "534D5400"
	paymentChannelClaimPrefix  = "434C4D00"
	txSigPrefix                = "53545800"
	batchPrefix                = "42434800"
	unlModifyTransactionType   = "UNLModify"
	xrplZeroAccount            = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"
	// maxSafeFloat64Int is the largest integer (2^53 - 1) that IEEE-754 float64
	// represents without losing unit precision.
	maxSafeFloat64Int = 1<<53 - 1
)

// Encode converts a JSON transaction object to a hex string in the canonical binary format.
// The binary format is defined in XRPL's core codebase.
func Encode(json map[string]any) (string, error) {
	st := types.NewSTObject(serdes.NewBinarySerializer(serdes.NewFieldIDCodec(definitions.Get())))

	filteredJSON := make(map[string]any, len(json))
	for k, v := range json {
		if definitions.Get().Fields[k] != nil {
			filteredJSON[k] = v
		}
	}

	overrides, err := transactionRawFieldValueOverrides(filteredJSON)
	if err != nil {
		return "", err
	}
	if overrides != nil {
		// UInt16 expects a built-in string. Normalize only the private copy used for encoding.
		filteredJSON["TransactionType"] = unlModifyTransactionType
	}

	b, err := st.FromJSONWithRawFieldValueOverrides(filteredJSON, overrides)
	if err != nil {
		return "", err
	}

	return hexutil.EncodeToUpperHex(b), nil
}

func transactionRawFieldValueOverrides(json map[string]any) (types.RawFieldValueOverrides, error) {
	transactionType, ok := typecheck.ToString(json["TransactionType"])
	if !ok || transactionType != unlModifyTransactionType {
		return nil, nil
	}

	if accountValue, present := json["Account"]; present {
		account, isString := typecheck.ToString(accountValue)
		if !isString {
			return nil, fmt.Errorf("%w; got %T", ErrInvalidUNLModifyAccount, accountValue)
		}
		if account != "" && account != xrplZeroAccount {
			return nil, fmt.Errorf("%w; got %q", ErrInvalidUNLModifyAccount, account)
		}
	}

	// rippled represents the Account of a consensus-generated UNLModify transaction as a
	// default STAccount. STAccount::add serializes that default as a zero-length value:
	// https://github.com/XRPLF/rippled/blob/d4c1359921f34a4e96c5c8483119e59f0e30e4df/src/libxrpl/protocol/STAccount.cpp#L71-L81
	return types.RawFieldValueOverrides{"Account": []byte{}}, nil
}

// EncodeForMultisigning encodes a transaction into binary format in preparation for providing one
// signature towards a multi-signed transaction.
// Only encodes fields that are intended to be signed.
// NOTE: The caller is responsible for setting SigningPubKey to "" for regular multisigning.
// This function preserves SigningPubKey. For role-specific signatures, use
// EncodeForMultisigningCounterparty or EncodeForMultisigningSponsor instead.
func EncodeForMultisigning(json map[string]any, xrpAccountID string) (string, error) {
	return encodeForMultisigning(json, xrpAccountID, txMultiSigPrefix)
}

func encodeForMultisigning(json map[string]any, xrpAccountID, prefix string) (string, error) {
	st := &types.AccountID{}

	suffix, err := st.FromJSON(xrpAccountID)
	if err != nil {
		return "", err
	}

	encoded, err := Encode(signingFieldsOnly(json))
	if err != nil {
		return "", err
	}

	return strings.ToUpper(prefix + encoded + hex.EncodeToString(suffix)), nil
}

// EncodeForSigning encodes a transaction into binary format in preparation for signing.
func EncodeForSigning(json map[string]any) (string, error) {
	return encodeForSigning(json, txSigPrefix)
}

// EncodeForSigningCounterparty prepares a counterparty signature payload.
// Requires fixCleanup3_4_0 on the target network.
func EncodeForSigningCounterparty(json map[string]any) (string, error) {
	return encodeForSigning(json, counterpartySigPrefix)
}

// EncodeForMultisigningCounterparty prepares a counterparty multisignature payload.
// Requires fixCleanup3_4_0. The caller must preserve the broker's SigningPubKey.
func EncodeForMultisigningCounterparty(json map[string]any, xrpAccountID string) (string, error) {
	return encodeForMultisigning(json, xrpAccountID, counterpartyMultiSigPrefix)
}

// EncodeForSigningSponsor prepares a sponsor signature payload.
// Requires fixCleanup3_4_0 on the target network.
func EncodeForSigningSponsor(json map[string]any) (string, error) {
	return encodeForSigning(json, sponsorSigPrefix)
}

// EncodeForMultisigningSponsor prepares a sponsor multisignature payload.
// Requires fixCleanup3_4_0. The caller's SigningPubKey is preserved.
func EncodeForMultisigningSponsor(json map[string]any, xrpAccountID string) (string, error) {
	return encodeForMultisigning(json, xrpAccountID, sponsorMultiSigPrefix)
}

func encodeForSigning(json map[string]any, prefix string) (string, error) {
	encoded, err := Encode(signingFieldsOnly(json))
	if err != nil {
		return "", err
	}

	return strings.ToUpper(prefix + encoded), nil
}

// signingFieldsOnly returns a new map containing only the fields from the JSON transaction that are signing fields.
func signingFieldsOnly(json map[string]any) map[string]any {
	signingFields := make(map[string]any, len(json))
	for k, v := range json {
		fi, _ := definitions.Get().GetFieldInstanceByFieldName(k)
		if fi != nil && fi.IsSigningField {
			signingFields[k] = v
		}
	}

	return signingFields
}

// EncodeForSigningClaim encodes a payment channel claim into binary format in preparation for signing.
// Amount must be a non-negative uint64 integer in drops (as an ASCII base-10 string, json.Number,
// integer type, or exact float64 integer <= 2^53-1; larger values must use a string, uint64, or json.Number).
func EncodeForSigningClaim(json map[string]any) (string, error) {
	if json["Channel"] == nil || json["Amount"] == nil {
		return "", ErrSigningClaimFieldNotFound
	}

	channel, err := types.NewHash256().FromJSON(json["Channel"])
	if err != nil {
		return "", err
	}

	drops, err := parseSigningClaimAmount(json["Amount"])
	if err != nil {
		return "", err
	}

	var amount [8]byte
	binary.BigEndian.PutUint64(amount[:], drops)

	return strings.ToUpper(paymentChannelClaimPrefix + hex.EncodeToString(channel) + hex.EncodeToString(amount[:])), nil
}

func parseSigningClaimAmount(value any) (uint64, error) {
	switch v := value.(type) {
	case string:
		return parseSigningClaimAmountString(v)
	case json.Number:
		return parseSigningClaimAmountString(v.String())
	case uint64:
		return v, nil
	case uint:
		return uint64(v), nil
	case uint32:
		return uint64(v), nil
	case uint16:
		return uint64(v), nil
	case uint8:
		return uint64(v), nil
	case int:
		if v < 0 {
			return 0, fmt.Errorf("%w: got %d", ErrInvalidSigningClaimAmount, v)
		}
		return uint64(v), nil
	case int64:
		if v < 0 {
			return 0, fmt.Errorf("%w: got %d", ErrInvalidSigningClaimAmount, v)
		}
		return uint64(v), nil
	case int32:
		if v < 0 {
			return 0, fmt.Errorf("%w: got %d", ErrInvalidSigningClaimAmount, v)
		}
		return uint64(v), nil
	case int16:
		if v < 0 {
			return 0, fmt.Errorf("%w: got %d", ErrInvalidSigningClaimAmount, v)
		}
		return uint64(v), nil
	case int8:
		if v < 0 {
			return 0, fmt.Errorf("%w: got %d", ErrInvalidSigningClaimAmount, v)
		}
		return uint64(v), nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) || v < 0 || v > maxSafeFloat64Int {
			return 0, fmt.Errorf("%w: got %v", ErrInvalidSigningClaimAmount, v)
		}
		return uint64(v), nil
	default:
		return 0, fmt.Errorf("%w: got %T", ErrInvalidSigningClaimAmount, value)
	}
}

func parseSigningClaimAmountString(s string) (uint64, error) {
	if s == "" {
		return 0, fmt.Errorf("%w: got %q", ErrInvalidSigningClaimAmount, s)
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("%w: got %q", ErrInvalidSigningClaimAmount, s)
		}
	}
	drops, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q: %w", ErrInvalidSigningClaimAmount, s, err)
	}
	return drops, nil
}

// EncodeForSigningBatch encodes a BatchV1_1 transaction payload in preparation for signing.
func EncodeForSigningBatch(json map[string]any) (string, error) {
	if json["account"] == nil {
		return "", ErrBatchAccountFieldNotFound
	}
	if json["sequence"] == nil {
		return "", ErrBatchSequenceFieldNotFound
	}
	if json["flags"] == nil {
		return "", ErrBatchFlagsFieldNotFound
	}
	if json["txIDs"] == nil {
		return "", ErrBatchTxIDsFieldNotFound
	}

	batchAccount, hasBatchAccount := json["batchAccount"]
	signerAccount, hasSignerAccount := json["signerAccount"]
	if hasSignerAccount && !hasBatchAccount {
		return "", ErrBatchSignerAccountWithoutBatchAccount
	}

	txIDs, ok := json["txIDs"].([]string)
	if !ok {
		return "", ErrBatchTxIDsNotArray
	}
	if _, ok = json["flags"].(uint32); !ok {
		return "", ErrBatchFlagsNotUInt32
	}

	txIDsLength := len(txIDs)
	if txIDsLength > math.MaxUint32 {
		return "", ErrBatchTxIDsLengthTooLong
	}

	var result strings.Builder
	result.WriteString(batchPrefix)

	accountBytes, err := (&types.AccountID{}).FromJSON(json["account"])
	if err != nil {
		return "", fmt.Errorf("encode BatchV1_1 account: %w", err)
	}
	result.WriteString(hex.EncodeToString(accountBytes))

	sequenceBytes, err := (&types.UInt32{}).FromJSON(json["sequence"])
	if err != nil {
		return "", fmt.Errorf("encode BatchV1_1 sequence: %w", err)
	}
	result.WriteString(hex.EncodeToString(sequenceBytes))

	flagsBytes, err := (&types.UInt32{}).FromJSON(json["flags"])
	if err != nil {
		return "", fmt.Errorf("encode BatchV1_1 flags: %w", err)
	}
	result.WriteString(hex.EncodeToString(flagsBytes))

	txIDsLengthBytes, err := (&types.UInt32{}).FromJSON(uint32(txIDsLength))
	if err != nil {
		return "", fmt.Errorf("encode BatchV1_1 txIDs length: %w", err)
	}
	result.WriteString(hex.EncodeToString(txIDsLengthBytes))

	for i, txID := range txIDs {
		txIDBytes, err := types.NewHash256().FromJSON(txID)
		if err != nil {
			return "", fmt.Errorf("encode BatchV1_1 txIDs[%d]: %w", i, err)
		}
		result.WriteString(hex.EncodeToString(txIDBytes))
	}

	if hasBatchAccount {
		batchAccountBytes, err := (&types.AccountID{}).FromJSON(batchAccount)
		if err != nil {
			return "", fmt.Errorf("encode BatchV1_1 batchAccount: %w", err)
		}
		result.WriteString(hex.EncodeToString(batchAccountBytes))
	}

	if hasSignerAccount {
		signerAccountBytes, err := (&types.AccountID{}).FromJSON(signerAccount)
		if err != nil {
			return "", fmt.Errorf("encode BatchV1_1 signerAccount: %w", err)
		}
		result.WriteString(hex.EncodeToString(signerAccountBytes))
	}

	return strings.ToUpper(result.String()), nil
}

// Decode decodes a hex string in the canonical binary format into a JSON transaction object.
func Decode(hexEncoded string) (map[string]any, error) {
	b, err := hex.DecodeString(hexEncoded)
	if err != nil {
		return nil, err
	}
	p := serdes.NewBinaryParser(b, definitions.Get())
	st := types.NewSTObject(serdes.NewBinarySerializer(serdes.NewFieldIDCodec(definitions.Get())))
	m, err := st.ToJSON(p, types.DecodeContext{})
	if err != nil {
		return nil, err
	}

	return m.(map[string]any), nil
}
