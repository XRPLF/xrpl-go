// Package binarycodec provides encoding and decoding functionality for XRPL binary format.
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
	counterpartySigPrefix      = "43505400"
	counterpartyMultiSigPrefix = "43504D00"
	sponsorSigPrefix           = "53504E00"
	sponsorMultiSigPrefix      = "53504D00"
	txMultiSigPrefix           = "534D5400"
	paymentChannelClaimPrefix  = "CLM\x00" // 0x434C4D00
	txSigPrefix                = "53545800"
	batchPrefix                = "42434800"
	unlModifyTransactionType   = "UNLModify"
	xrplZeroAccount            = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"
)

// Codec encodes and decodes XRPL binary payloads using a fixed Definitions instance.
// A zero Codec or a Codec created with nil Definitions uses the default embedded definitions.
// A Codec is safe for concurrent use by multiple goroutines provided its Definitions are not mutated.
type Codec struct {
	defs *definitions.Definitions
}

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

// Encode converts a JSON transaction object to a hex string in the canonical binary format
// using the default embedded definitions.
func Encode(json map[string]any) (string, error) {
	return NewCodec(nil).Encode(json)
}

// EncodeWithDefinitions converts a JSON transaction object to a hex string in the canonical binary format
// using defs. When defs is nil, it uses the default embedded definitions.
func EncodeWithDefinitions(json map[string]any, defs *definitions.Definitions) (string, error) {
	return NewCodec(defs).Encode(json)
}

// Encode converts a JSON transaction object to a hex string in the canonical binary format.
// The binary format is defined in XRPL's core codebase.
func (c *Codec) Encode(json map[string]any) (string, error) {
	defs := c.definitions()
	st := types.NewSTObjectWithDefinitions(
		serdes.NewBinarySerializer(serdes.NewFieldIDCodec(defs)),
		defs,
	)

	filteredJSON := make(map[string]any, len(json))
	for k, v := range json {
		if defs.Fields[k] != nil {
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
	return NewCodec(nil).EncodeForMultisigning(json, xrpAccountID)
}

// EncodeForMultisigningWithDefinitions encodes a transaction for multi-signing using defs.
// When defs is nil, it uses the default embedded definitions.
func EncodeForMultisigningWithDefinitions(json map[string]any, xrpAccountID string, defs *definitions.Definitions) (string, error) {
	return NewCodec(defs).EncodeForMultisigning(json, xrpAccountID)
}

// EncodeForMultisigning encodes a transaction for multi-signing using the Codec's definitions.
func (c *Codec) EncodeForMultisigning(json map[string]any, xrpAccountID string) (string, error) {
	return c.encodeForMultisigning(json, xrpAccountID, txMultiSigPrefix)
}

func (c *Codec) encodeForMultisigning(json map[string]any, xrpAccountID, prefix string) (string, error) {
	st := &types.AccountID{}

	suffix, err := st.FromJSON(xrpAccountID)
	if err != nil {
		return "", err
	}

	encoded, err := c.Encode(signingFieldsOnly(json, c.definitions()))
	if err != nil {
		return "", err
	}

	return strings.ToUpper(prefix + encoded + hex.EncodeToString(suffix)), nil
}

// EncodeForSigning encodes a transaction into binary format in preparation for signing.
func EncodeForSigning(json map[string]any) (string, error) {
	return NewCodec(nil).EncodeForSigning(json)
}

// EncodeForSigningWithDefinitions encodes a transaction for signing using defs.
// When defs is nil, it uses the default embedded definitions.
func EncodeForSigningWithDefinitions(json map[string]any, defs *definitions.Definitions) (string, error) {
	return NewCodec(defs).EncodeForSigning(json)
}

// EncodeForSigning encodes a transaction for signing using the Codec's definitions.
func (c *Codec) EncodeForSigning(json map[string]any) (string, error) {
	return c.encodeForSigning(json, txSigPrefix)
}

// EncodeForSigningCounterparty prepares a counterparty signature payload.
// Requires fixCleanup3_4_0 on the target network.
func EncodeForSigningCounterparty(json map[string]any) (string, error) {
	return NewCodec(nil).EncodeForSigningCounterparty(json)
}

// EncodeForSigningCounterpartyWithDefinitions prepares a counterparty signature payload using defs.
// When defs is nil, it uses the default embedded definitions.
func EncodeForSigningCounterpartyWithDefinitions(json map[string]any, defs *definitions.Definitions) (string, error) {
	return NewCodec(defs).EncodeForSigningCounterparty(json)
}

// EncodeForSigningCounterparty prepares a counterparty signature payload using the Codec's definitions.
func (c *Codec) EncodeForSigningCounterparty(json map[string]any) (string, error) {
	return c.encodeForSigning(json, counterpartySigPrefix)
}

// EncodeForMultisigningCounterparty prepares a counterparty multisignature payload.
// Requires fixCleanup3_4_0. The caller must preserve the broker's SigningPubKey.
func EncodeForMultisigningCounterparty(json map[string]any, xrpAccountID string) (string, error) {
	return NewCodec(nil).EncodeForMultisigningCounterparty(json, xrpAccountID)
}

// EncodeForMultisigningCounterpartyWithDefinitions prepares a counterparty multisignature payload using defs.
// When defs is nil, it uses the default embedded definitions.
func EncodeForMultisigningCounterpartyWithDefinitions(json map[string]any, xrpAccountID string, defs *definitions.Definitions) (string, error) {
	return NewCodec(defs).EncodeForMultisigningCounterparty(json, xrpAccountID)
}

// EncodeForMultisigningCounterparty prepares a counterparty multisignature payload using the Codec's definitions.
func (c *Codec) EncodeForMultisigningCounterparty(json map[string]any, xrpAccountID string) (string, error) {
	return c.encodeForMultisigning(json, xrpAccountID, counterpartyMultiSigPrefix)
}

// EncodeForSigningSponsor prepares a sponsor signature payload.
// Requires fixCleanup3_4_0 on the target network.
func EncodeForSigningSponsor(json map[string]any) (string, error) {
	return NewCodec(nil).EncodeForSigningSponsor(json)
}

// EncodeForSigningSponsorWithDefinitions prepares a sponsor signature payload using defs.
// When defs is nil, it uses the default embedded definitions.
func EncodeForSigningSponsorWithDefinitions(json map[string]any, defs *definitions.Definitions) (string, error) {
	return NewCodec(defs).EncodeForSigningSponsor(json)
}

// EncodeForSigningSponsor prepares a sponsor signature payload using the Codec's definitions.
func (c *Codec) EncodeForSigningSponsor(json map[string]any) (string, error) {
	return c.encodeForSigning(json, sponsorSigPrefix)
}

// EncodeForMultisigningSponsor prepares a sponsor multisignature payload.
// Requires fixCleanup3_4_0. The caller's SigningPubKey is preserved.
func EncodeForMultisigningSponsor(json map[string]any, xrpAccountID string) (string, error) {
	return NewCodec(nil).EncodeForMultisigningSponsor(json, xrpAccountID)
}

// EncodeForMultisigningSponsorWithDefinitions prepares a sponsor multisignature payload using defs.
// When defs is nil, it uses the default embedded definitions.
func EncodeForMultisigningSponsorWithDefinitions(json map[string]any, xrpAccountID string, defs *definitions.Definitions) (string, error) {
	return NewCodec(defs).EncodeForMultisigningSponsor(json, xrpAccountID)
}

// EncodeForMultisigningSponsor prepares a sponsor multisignature payload using the Codec's definitions.
func (c *Codec) EncodeForMultisigningSponsor(json map[string]any, xrpAccountID string) (string, error) {
	return c.encodeForMultisigning(json, xrpAccountID, sponsorMultiSigPrefix)
}

func (c *Codec) encodeForSigning(json map[string]any, prefix string) (string, error) {
	encoded, err := c.Encode(signingFieldsOnly(json, c.definitions()))
	if err != nil {
		return "", err
	}

	return strings.ToUpper(prefix + encoded), nil
}

// signingFieldsOnly returns a new map containing only the fields from the JSON transaction that are signing fields.
func signingFieldsOnly(json map[string]any, defs *definitions.Definitions) map[string]any {
	signingFields := make(map[string]any, len(json))
	for k, v := range json {
		fi, _ := defs.GetFieldInstanceByFieldName(k)
		if fi != nil && fi.IsSigningField {
			signingFields[k] = v
		}
	}

	return signingFields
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
	copy(payload[0:4], paymentChannelClaimPrefix)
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

// Decode decodes a hex string in the canonical binary format into a JSON transaction object
// using the default embedded definitions.
func Decode(hexEncoded string) (map[string]any, error) {
	return NewCodec(nil).Decode(hexEncoded)
}

// DecodeWithDefinitions decodes a hex string in the canonical binary format into a JSON transaction object
// using defs. When defs is nil, it uses the default embedded definitions.
func DecodeWithDefinitions(hexEncoded string, defs *definitions.Definitions) (map[string]any, error) {
	return NewCodec(defs).Decode(hexEncoded)
}

// Decode decodes a hex string in the canonical binary format into a JSON transaction object
// using the Codec's definitions.
func (c *Codec) Decode(hexEncoded string) (map[string]any, error) {
	b, err := hex.DecodeString(hexEncoded)
	if err != nil {
		return nil, err
	}
	defs := c.definitions()
	p := serdes.NewBinaryParser(b, defs)
	st := types.NewSTObjectWithDefinitions(
		serdes.NewBinarySerializer(serdes.NewFieldIDCodec(defs)),
		defs,
	)
	m, err := st.ToJSON(p, types.DecodeContext{})
	if err != nil {
		return nil, err
	}

	return m.(map[string]any), nil
}
