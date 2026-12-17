// Package binarycodec serializes XRPL objects and prepares signing payloads.
// [Encode] and [Decode] use hex strings. [EncodeBytes] and [DecodeBytes]
// operate on raw bytes. Package functions use the embedded definitions.
// Use [NewCodec] to work with a separate set of definitions.
package binarycodec

import (
	"encoding/binary"
	"encoding/hex"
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
	// TxSigningPrefix is the 4-byte prefix for single-signing an unsigned transaction ('STX\0').
	TxSigningPrefix uint32 = 0x53545800

	counterpartySigPrefix      uint32 = 0x43505400 // "CPT\0"
	counterpartyMultiSigPrefix uint32 = 0x43504D00 // "CPM\0"
	sponsorSigPrefix           uint32 = 0x53504E00 // "SPN\0"
	sponsorMultiSigPrefix      uint32 = 0x53504D00 // "SPM\0"
	txMultiSigPrefix           uint32 = 0x534D5400 // "SMT\0"
	paymentChannelClaimPrefix  uint32 = 0x434C4D00 // "CLM\0"
	batchPrefix                uint32 = 0x42434800 // "BCH\0"
	unlModifyTransactionType          = "UNLModify"
	xrplZeroAccount                   = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"
)

// Codec encodes and decodes XRPL binary payloads using a fixed Definitions instance.
// A zero Codec or a Codec created with nil Definitions uses the default embedded definitions.
// A Codec is safe for concurrent use by multiple goroutines provided its Definitions are not mutated.
type Codec struct {
	defs *definitions.Definitions
}

var defaultCodec = &Codec{}

// NewCodec returns a Codec bound to defs.
// If defs is nil, it uses the default embedded definitions.
func NewCodec(defs *definitions.Definitions) *Codec {
	if defs == nil {
		defs = definitions.Get()
	}
	return &Codec{defs: defs}
}

func (c *Codec) definitions() *definitions.Definitions {
	if c == nil || c.defs == nil {
		return definitions.Get()
	}
	return c.defs
}

// Encode serializes an XRPL field map to canonical uppercase hex.
// Unknown STObject fields return an error at every depth, including objects inside arrays.
// Specialized values such as Amount read only their known JSON keys.
func Encode(json map[string]any) (string, error) {
	return defaultCodec.Encode(json)
}

// Encode serializes an XRPL field map to uppercase hex using the Codec's definitions.
func (c *Codec) Encode(json map[string]any) (string, error) {
	b, err := c.EncodeBytes(json)
	if err != nil {
		return "", err
	}

	return hexutil.EncodeToUpperHex(b), nil
}

// EncodeBytes converts a JSON object to raw bytes in the canonical XRPL binary format
// using the default embedded definitions.
func EncodeBytes(json map[string]any) ([]byte, error) {
	return defaultCodec.EncodeBytes(json)
}

// EncodeBytes converts a JSON object to raw bytes in the canonical XRPL binary format
// using the Codec's definitions.
func (c *Codec) EncodeBytes(json map[string]any) ([]byte, error) {
	defs := c.definitions()
	st := types.NewSTObjectWithDefinitions(
		serdes.NewBinarySerializer(serdes.NewFieldIDCodec(defs)),
		defs,
	)

	overrides, err := transactionRawFieldValueOverrides(defs, json)
	if err != nil {
		return nil, err
	}

	return st.FromJSONWithRawFieldValueOverrides(json, overrides)
}

func transactionRawFieldValueOverrides(defs *definitions.Definitions, json map[string]any) (types.RawFieldValueOverrides, error) {
	txType, ok := defs.TransactionTypeName(json["TransactionType"])
	if !ok || txType != unlModifyTransactionType {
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
	return defaultCodec.EncodeForMultisigning(json, xrpAccountID)
}

// EncodeForMultisigning encodes a transaction for multi-signing using the Codec's definitions.
func (c *Codec) EncodeForMultisigning(json map[string]any, xrpAccountID string) (string, error) {
	return c.encodeForMultisigning(json, xrpAccountID, txMultiSigPrefix)
}

func (c *Codec) encodeForMultisigning(json map[string]any, xrpAccountID string, prefix uint32) (string, error) {
	st := &types.AccountID{}

	suffix, err := st.FromJSON(xrpAccountID)
	if err != nil {
		return "", err
	}

	signingFields, err := signingFieldsOnly(json, c.definitions())
	if err != nil {
		return "", err
	}

	encoded, err := c.EncodeBytes(signingFields)
	if err != nil {
		return "", err
	}

	out := make([]byte, 4+len(encoded)+len(suffix))
	binary.BigEndian.PutUint32(out[:4], prefix)
	copy(out[4:4+len(encoded)], encoded)
	copy(out[4+len(encoded):], suffix)

	return hexutil.EncodeToUpperHex(out), nil
}

// EncodeForSigning encodes a transaction into binary format in preparation for signing
// using the default embedded definitions.
func EncodeForSigning(json map[string]any) (string, error) {
	return defaultCodec.EncodeForSigning(json)
}

// EncodeForSigning encodes a transaction for signing using the Codec's definitions.
func (c *Codec) EncodeForSigning(json map[string]any) (string, error) {
	return c.encodeForSigning(json, TxSigningPrefix)
}

// EncodeForSigningBytes encodes a transaction into raw binary bytes in preparation for signing,
// prefixed with the single-signing prefix ('STX\0'), using the default embedded definitions.
func EncodeForSigningBytes(json map[string]any) ([]byte, error) {
	return defaultCodec.EncodeForSigningBytes(json)
}

// EncodeForSigningBytes encodes a transaction into raw binary bytes in preparation for signing,
// prefixed with the single-signing prefix ('STX\0'), using the Codec's definitions.
func (c *Codec) EncodeForSigningBytes(json map[string]any) ([]byte, error) {
	return c.encodeForSigningBytes(json, TxSigningPrefix)
}

// EncodeForSigningCounterparty prepares a counterparty signature payload.
// Requires fixCleanup3_4_0 on the target network.
func EncodeForSigningCounterparty(json map[string]any) (string, error) {
	return defaultCodec.EncodeForSigningCounterparty(json)
}

// EncodeForSigningCounterparty prepares a counterparty signature payload using the Codec's definitions.
func (c *Codec) EncodeForSigningCounterparty(json map[string]any) (string, error) {
	return c.encodeForSigning(json, counterpartySigPrefix)
}

// EncodeForMultisigningCounterparty prepares a counterparty multisignature payload.
// Requires fixCleanup3_4_0. The caller must preserve the broker's SigningPubKey.
func EncodeForMultisigningCounterparty(json map[string]any, xrpAccountID string) (string, error) {
	return defaultCodec.EncodeForMultisigningCounterparty(json, xrpAccountID)
}

// EncodeForMultisigningCounterparty prepares a counterparty multisignature payload using the Codec's definitions.
func (c *Codec) EncodeForMultisigningCounterparty(json map[string]any, xrpAccountID string) (string, error) {
	return c.encodeForMultisigning(json, xrpAccountID, counterpartyMultiSigPrefix)
}

// EncodeForSigningSponsor prepares a sponsor signature payload.
// Requires fixCleanup3_4_0 on the target network.
func EncodeForSigningSponsor(json map[string]any) (string, error) {
	return defaultCodec.EncodeForSigningSponsor(json)
}

// EncodeForSigningSponsor prepares a sponsor signature payload using the Codec's definitions.
func (c *Codec) EncodeForSigningSponsor(json map[string]any) (string, error) {
	return c.encodeForSigning(json, sponsorSigPrefix)
}

// EncodeForMultisigningSponsor prepares a sponsor multisignature payload.
// Requires fixCleanup3_4_0. The caller's SigningPubKey is preserved.
func EncodeForMultisigningSponsor(json map[string]any, xrpAccountID string) (string, error) {
	return defaultCodec.EncodeForMultisigningSponsor(json, xrpAccountID)
}

// EncodeForMultisigningSponsor prepares a sponsor multisignature payload using the Codec's definitions.
func (c *Codec) EncodeForMultisigningSponsor(json map[string]any, xrpAccountID string) (string, error) {
	return c.encodeForMultisigning(json, xrpAccountID, sponsorMultiSigPrefix)
}

func (c *Codec) encodeForSigning(json map[string]any, prefix uint32) (string, error) {
	b, err := c.encodeForSigningBytes(json, prefix)
	if err != nil {
		return "", err
	}

	return hexutil.EncodeToUpperHex(b), nil
}

func (c *Codec) encodeForSigningBytes(json map[string]any, prefix uint32) ([]byte, error) {
	signingFields, err := signingFieldsOnly(json, c.definitions())
	if err != nil {
		return nil, err
	}

	encoded, err := c.EncodeBytes(signingFields)
	if err != nil {
		return nil, err
	}

	out := make([]byte, 4+len(encoded))
	binary.BigEndian.PutUint32(out[:4], prefix)
	copy(out[4:], encoded)
	return out, nil
}

// signingFieldsOnly returns a new map excluding known non-signing fields.
// Unknown fields are preserved so STObject enforces the single unknown-field rule across all
// transaction encoders, and skipped non-signing STObject/STArray containers have their nested
// STObject field names checked before exclusion.
func signingFieldsOnly(json map[string]any, defs *definitions.Definitions) (map[string]any, error) {
	signingFields := make(map[string]any, len(json))
	for k, v := range json {
		if fi := defs.Fields[k]; fi != nil && !fi.IsSigningField {
			if err := validateNonSigningContainerFieldNames(defs, fi.Type, v, 1); err != nil {
				return nil, err
			}
			continue
		}
		signingFields[k] = v
	}

	return signingFields, nil
}

func validateNonSigningContainerFieldNames(defs *definitions.Definitions, fieldType string, value any, depth int) error {
	switch fieldType {
	case "STObject":
		obj, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		for k, v := range obj {
			if depth >= types.MaxNestingDepth {
				return fmt.Errorf("%s: %w", k, types.ErrMaxNestingDepth)
			}
			fi, err := defs.GetFieldInstanceByFieldName(k)
			if err != nil {
				return err
			}
			if err := validateNonSigningContainerFieldNames(defs, fi.Type, v, depth+1); err != nil {
				return err
			}
		}
	case "STArray":
		switch items := value.(type) {
		case []any:
			for _, item := range items {
				if err := validateNonSigningContainerFieldNames(defs, "STObject", item, depth); err != nil {
					return err
				}
			}
		case []map[string]any:
			for _, item := range items {
				if err := validateNonSigningContainerFieldNames(defs, "STObject", item, depth); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// EncodeForSigningClaim encodes a payment channel claim into binary format in preparation for signing.
// Amount must be an ASCII base-10 string representing a non-negative uint64 integer in drops.
// Returns ErrSigningClaimFieldNotFound if Channel or Amount is missing, or ErrInvalidSigningClaimAmount
// if Amount is not a valid drops integer string.
func EncodeForSigningClaim(json map[string]any) (string, error) {
	if json["Channel"] == nil || json["Amount"] == nil {
		return "", ErrSigningClaimFieldNotFound
	}

	channel, err := types.NewHash256().FromJSON(json["Channel"])
	if err != nil {
		return "", err
	}

	amountStr, ok := json["Amount"].(string)
	if !ok {
		return "", fmt.Errorf("%w: got %T", ErrInvalidSigningClaimAmount, json["Amount"])
	}
	drops, err := strconv.ParseUint(amountStr, 10, 64)
	if err != nil {
		return "", fmt.Errorf("%w: got %q: %w", ErrInvalidSigningClaimAmount, amountStr, err)
	}

	var payload [44]byte
	binary.BigEndian.PutUint32(payload[0:4], paymentChannelClaimPrefix)
	copy(payload[4:36], channel)
	binary.BigEndian.PutUint64(payload[36:44], drops)

	return hexutil.EncodeToUpperHex(payload[:]), nil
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
	var prefixBytes [4]byte
	binary.BigEndian.PutUint32(prefixBytes[:], batchPrefix)
	result.WriteString(hexutil.EncodeToUpperHex(prefixBytes[:]))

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

// Decode parses a hex-encoded XRPL object into a field map. It rejects
// duplicate fields and unexpected top-level object or array end markers.
func Decode(hexEncoded string) (map[string]any, error) {
	return defaultCodec.Decode(hexEncoded)
}

// Decode parses a hex-encoded XRPL object using the Codec's definitions.
func (c *Codec) Decode(hexEncoded string) (map[string]any, error) {
	b, err := hex.DecodeString(hexEncoded)
	if err != nil {
		return nil, err
	}
	return c.DecodeBytes(b)
}

// DecodeBytes decodes raw bytes in the canonical XRPL binary format into a JSON object
// using the default embedded definitions.
func DecodeBytes(b []byte) (map[string]any, error) {
	return defaultCodec.DecodeBytes(b)
}

// DecodeBytes decodes raw bytes in the canonical XRPL binary format into a JSON object
// using the Codec's definitions.
func (c *Codec) DecodeBytes(b []byte) (map[string]any, error) {
	defs := c.definitions()
	p := serdes.NewBinaryParser(b, defs)
	st := types.NewSTObjectWithDefinitions(nil, defs)
	m, err := st.ToJSON(p, types.DecodeContext{})
	if err != nil {
		return nil, err
	}

	return m.(map[string]any), nil
}
