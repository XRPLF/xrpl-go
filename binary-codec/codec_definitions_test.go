package binarycodec

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/stretchr/testify/require"
)

func buildCustomTestDefinitions(t *testing.T, txCode int, tagNth int, resultCode int, ledgerCode int) *definitions.Definitions {
	t.Helper()

	var raw map[string]any
	require.NoError(t, json.Unmarshal(definitions.DefaultDefinitionsJSON(), &raw))

	fields := raw["FIELDS"].([]any)
	fields = append(fields,
		[]any{
			"CustomTag",
			map[string]any{
				"nth":            tagNth,
				"isVLEncoded":    false,
				"isSerialized":   true,
				"isSigningField": true,
				"type":           "UInt32",
			},
		},
		[]any{
			"CustomNonSigning",
			map[string]any{
				"nth":            tagNth + 1,
				"isVLEncoded":    false,
				"isSerialized":   true,
				"isSigningField": false,
				"type":           "UInt32",
			},
		},
		[]any{
			"CustomInner",
			map[string]any{
				"nth":            tagNth,
				"isVLEncoded":    false,
				"isSerialized":   true,
				"isSigningField": true,
				"type":           "STObject",
			},
		},
		[]any{
			"CustomItems",
			map[string]any{
				"nth":            tagNth,
				"isVLEncoded":    false,
				"isSerialized":   true,
				"isSigningField": true,
				"type":           "STArray",
			},
		},
		[]any{
			"CustomItem",
			map[string]any{
				"nth":            tagNth + 1,
				"isVLEncoded":    false,
				"isSerialized":   true,
				"isSigningField": true,
				"type":           "STObject",
			},
		},
	)
	raw["FIELDS"] = fields

	txTypes := raw["TRANSACTION_TYPES"].(map[string]any)
	txTypes["CustomSidechainTx"] = txCode

	txResults := raw["TRANSACTION_RESULTS"].(map[string]any)
	txResults["tecCUSTOM_ERR"] = resultCode

	ledgerTypes := raw["LEDGER_ENTRY_TYPES"].(map[string]any)
	ledgerTypes["CustomLedgerObj"] = ledgerCode

	encoded, err := json.Marshal(raw)
	require.NoError(t, err)

	defs, err := definitions.LoadDefinitions(encoded)
	require.NoError(t, err)
	return defs
}

func TestCustomDefinitionsEncodeDecodeRoundTrip(t *testing.T) {
	customDefs := buildCustomTestDefinitions(t, 250, 99, 210, 200)

	tx := map[string]any{
		"TransactionType":  "CustomSidechainTx",
		"Account":          "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		"Fee":              "10",
		"Sequence":         uint32(1),
		"CustomTag":        uint32(42),
		"CustomNonSigning": uint32(7),
		"CustomInner": map[string]any{
			"CustomTag":         uint32(99),
			"TransactionResult": "tecCUSTOM_ERR",
		},
		"CustomItems": []any{
			map[string]any{
				"CustomItem": map[string]any{
					"CustomTag":       uint32(123),
					"LedgerEntryType": "CustomLedgerObj",
					"PermissionValue": "CustomSidechainTx",
				},
			},
		},
	}

	// Per-call EncodeWithDefinitions / DecodeWithDefinitions round-trip.
	encoded, err := EncodeWithDefinitions(tx, customDefs)
	require.NoError(t, err)
	require.NotEmpty(t, encoded)

	decoded, err := DecodeWithDefinitions(encoded, customDefs)
	require.NoError(t, err)
	require.Equal(t, tx, decoded)

	// Codec instance produces identical output.
	codec := NewCodec(customDefs)
	encodedViaCodec, err := codec.Encode(tx)
	require.NoError(t, err)
	require.Equal(t, encoded, encodedViaCodec)

	decodedViaCodec, err := codec.Decode(encodedViaCodec)
	require.NoError(t, err)
	require.Equal(t, tx, decodedViaCodec)

	// Default singleton must NOT recognize custom definitions.
	_, err = Decode(encoded)
	require.Error(t, err)
	_, err = Encode(tx)
	require.Error(t, err)
}

func TestCustomDefinitionsUInt16FieldScopedEnums(t *testing.T) {
	var raw map[string]any
	require.NoError(t, json.Unmarshal(definitions.DefaultDefinitionsJSON(), &raw))

	// Define the same name with distinct codes in TRANSACTION_TYPES (250) and LEDGER_ENTRY_TYPES (200).
	raw["TRANSACTION_TYPES"].(map[string]any)["SharedCustomType"] = 250
	raw["LEDGER_ENTRY_TYPES"].(map[string]any)["SharedCustomType"] = 200

	encodedDefs, err := json.Marshal(raw)
	require.NoError(t, err)
	customDefs, err := definitions.LoadDefinitions(encodedDefs)
	require.NoError(t, err)

	txBlob, err := EncodeWithDefinitions(map[string]any{
		"TransactionType": "SharedCustomType",
	}, customDefs)
	require.NoError(t, err)
	// Field header 0x12 (UInt16, nth=2 TransactionType) + uint16(250) = 0x00FA.
	require.Equal(t, "1200FA", txBlob)

	leBlob, err := EncodeWithDefinitions(map[string]any{
		"LedgerEntryType": "SharedCustomType",
	}, customDefs)
	require.NoError(t, err)
	// Field header 0x11 (UInt16, nth=1 LedgerEntryType) + uint16(200) = 0x00C8.
	require.Equal(t, "1100C8", leBlob)

	decodedTx, err := DecodeWithDefinitions(txBlob, customDefs)
	require.NoError(t, err)
	require.Equal(t, "SharedCustomType", decodedTx["TransactionType"])

	decodedLE, err := DecodeWithDefinitions(leBlob, customDefs)
	require.NoError(t, err)
	require.Equal(t, "SharedCustomType", decodedLE["LedgerEntryType"])
}

func TestCustomDefinitionsUInt8FieldScopedEnums(t *testing.T) {
	type namedResult string

	customDefs := buildCustomTestDefinitions(t, 250, 99, 210, 200)

	// TransactionResult accepts plain and named string enum values.
	blob, err := EncodeWithDefinitions(map[string]any{
		"TransactionResult": namedResult("tecCUSTOM_ERR"),
	}, customDefs)
	require.NoError(t, err)
	decoded, err := DecodeWithDefinitions(blob, customDefs)
	require.NoError(t, err)
	require.Equal(t, "tecCUSTOM_ERR", decoded["TransactionResult"])

	// Non-enum UInt8 fields reject transaction result strings instead of encoding them as codes.
	for _, fieldName := range []string{"UNLModifyDisabling", "TickSize"} {
		t.Run(fieldName, func(t *testing.T) {
			_, err := EncodeWithDefinitions(map[string]any{
				fieldName: "tecCUSTOM_ERR",
			}, customDefs)
			require.ErrorIs(t, err, types.ErrUInt8OutOfRange)
		})
	}
}

func TestCustomDefinitionsDecodeEnumTypeMismatchDoesNotPanic(t *testing.T) {
	tests := []struct {
		name      string
		fieldName string
		wireType  string
		value     any
	}{
		{name: "TransactionType as UInt32", fieldName: "TransactionType", wireType: "UInt32", value: uint32(0)},
		{name: "TransactionResult as UInt32", fieldName: "TransactionResult", wireType: "UInt32", value: uint32(0)},
		{name: "LedgerEntryType as UInt32", fieldName: "LedgerEntryType", wireType: "UInt32", value: uint32(97)},
		{name: "PermissionValue as UInt16", fieldName: "PermissionValue", wireType: "UInt16", value: uint16(1)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw := map[string]any{
				"TYPES": map[string]int32{
					"UInt16": 1,
					"UInt32": 2,
				},
				"LEDGER_ENTRY_TYPES":  map[string]int32{"AccountRoot": 97},
				"TRANSACTION_RESULTS": map[string]int32{"tesSUCCESS": 0},
				"TRANSACTION_TYPES":   map[string]int32{"Payment": 0},
				"FIELDS": []any{
					[]any{
						tc.fieldName,
						map[string]any{
							"nth":            1,
							"isVLEncoded":    false,
							"isSerialized":   true,
							"isSigningField": true,
							"type":           tc.wireType,
						},
					},
				},
			}
			encodedDefs, err := json.Marshal(raw)
			require.NoError(t, err)
			customDefs, err := definitions.LoadDefinitions(encodedDefs)
			require.NoError(t, err)

			blob, err := EncodeWithDefinitions(map[string]any{tc.fieldName: tc.value}, customDefs)
			require.NoError(t, err)

			var decoded map[string]any
			require.NotPanics(t, func() {
				decoded, err = DecodeWithDefinitions(blob, customDefs)
			})
			require.Error(t, err)
			require.Nil(t, decoded)
		})
	}
}

func TestCustomDefinitionsSigningHelpers(t *testing.T) {
	customDefs := buildCustomTestDefinitions(t, 250, 99, 210, 200)
	const signer = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"

	tx := map[string]any{
		"TransactionType":  "CustomSidechainTx",
		"Account":          signer,
		"Fee":              "10",
		"Sequence":         uint32(1),
		"CustomTag":        uint32(42),
		"CustomNonSigning": uint32(7),
	}

	// Signing payload includes CustomTag (isSigningField: true) and omits CustomNonSigning (isSigningField: false).
	signingHex, err := EncodeForSigningWithDefinitions(tx, customDefs)
	require.NoError(t, err)
	require.Greater(t, len(signingHex), len(txSigPrefix))
	require.Equal(t, txSigPrefix, signingHex[:len(txSigPrefix)])

	decodedSigningBody, err := DecodeWithDefinitions(signingHex[len(txSigPrefix):], customDefs)
	require.NoError(t, err)
	require.Equal(t, uint32(42), decodedSigningBody["CustomTag"])
	require.NotContains(t, decodedSigningBody, "CustomNonSigning")

	// Verify multisigning, counterparty, and sponsor signing helpers with custom definitions.
	multiHex, err := EncodeForMultisigningWithDefinitions(tx, signer, customDefs)
	require.NoError(t, err)
	require.Equal(t, txMultiSigPrefix, multiHex[:len(txMultiSigPrefix)])

	cpHex, err := EncodeForSigningCounterpartyWithDefinitions(tx, customDefs)
	require.NoError(t, err)
	require.Equal(t, counterpartySigPrefix, cpHex[:len(counterpartySigPrefix)])

	cpMultiHex, err := EncodeForMultisigningCounterpartyWithDefinitions(tx, signer, customDefs)
	require.NoError(t, err)
	require.Equal(t, counterpartyMultiSigPrefix, cpMultiHex[:len(counterpartyMultiSigPrefix)])

	spHex, err := EncodeForSigningSponsorWithDefinitions(tx, customDefs)
	require.NoError(t, err)
	require.Equal(t, sponsorSigPrefix, spHex[:len(sponsorSigPrefix)])

	spMultiHex, err := EncodeForMultisigningSponsorWithDefinitions(tx, signer, customDefs)
	require.NoError(t, err)
	require.Equal(t, sponsorMultiSigPrefix, spMultiHex[:len(sponsorMultiSigPrefix)])
}

func TestCustomDefinitionsNilFallback(t *testing.T) {
	tx := map[string]any{
		"TransactionType": "Payment",
		"Account":         "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		"Destination":     "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		"Amount":          "1000000",
		"Fee":             "12",
		"Sequence":        uint32(1),
	}

	want, err := Encode(tx)
	require.NoError(t, err)

	gotNil, err := EncodeWithDefinitions(tx, nil)
	require.NoError(t, err)
	require.Equal(t, want, gotNil)

	gotZero, err := (&Codec{}).Encode(tx)
	require.NoError(t, err)
	require.Equal(t, want, gotZero)

	decodedNil, err := DecodeWithDefinitions(want, nil)
	require.NoError(t, err)
	require.Equal(t, tx, decodedNil)
}

func TestCustomDefinitionsConcurrentIsolation(t *testing.T) {
	t.Parallel()

	defsA := buildCustomTestDefinitions(t, 250, 99, 210, 200)
	defsB := buildCustomTestDefinitions(t, 251, 105, 211, 201)

	standardTx := map[string]any{
		"TransactionType": "Payment",
		"Account":         "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		"Destination":     "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		"Amount":          "1000000",
		"Fee":             "12",
		"Sequence":        uint32(1),
	}

	customTx := func(tag uint32) map[string]any {
		return map[string]any{
			"TransactionType": "CustomSidechainTx",
			"Account":         "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			"Fee":             "10",
			"Sequence":        uint32(1),
			"CustomTag":       tag,
			"CustomInner": map[string]any{
				"CustomTag":         tag + 1,
				"TransactionResult": "tecCUSTOM_ERR",
			},
			"CustomItems": []any{
				map[string]any{
					"CustomItem": map[string]any{
						"CustomTag":       tag + 2,
						"LedgerEntryType": "CustomLedgerObj",
					},
				},
			},
		}
	}

	t.Run("custom A", func(t *testing.T) {
		t.Parallel()
		for i := range 25 {
			tx := customTx(uint32(i + 1))
			blob, err := EncodeWithDefinitions(tx, defsA)
			require.NoError(t, err)
			decoded, err := DecodeWithDefinitions(blob, defsA)
			require.NoError(t, err)
			require.Equal(t, tx, decoded)
		}
	})

	t.Run("custom B", func(t *testing.T) {
		t.Parallel()
		for i := range 25 {
			tx := customTx(uint32(i + 100))
			blob, err := EncodeWithDefinitions(tx, defsB)
			require.NoError(t, err)
			decoded, err := DecodeWithDefinitions(blob, defsB)
			require.NoError(t, err)
			require.Equal(t, tx, decoded)
		}
	})

	t.Run("default singleton", func(t *testing.T) {
		t.Parallel()
		const workers = 8
		errCh := make(chan error, workers)
		var wg sync.WaitGroup
		for range workers {
			wg.Go(func() {
				for range 25 {
					blob, err := Encode(standardTx)
					if err != nil {
						errCh <- err
						return
					}
					decoded, err := Decode(blob)
					if err != nil {
						errCh <- err
						return
					}
					if !reflect.DeepEqual(standardTx, decoded) {
						errCh <- fmt.Errorf("decoded mismatch: got %v, want %v", decoded, standardTx)
						return
					}
				}
			})
		}
		wg.Wait()
		close(errCh)
		for err := range errCh {
			require.NoError(t, err)
		}
	})
}
