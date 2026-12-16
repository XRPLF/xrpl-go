package binarycodec

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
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

	codec := NewCodec(customDefs)
	encoded, err := codec.Encode(tx)
	require.NoError(t, err)
	require.NotEmpty(t, encoded)

	decoded, err := codec.Decode(encoded)
	require.NoError(t, err)
	require.Equal(t, tx, decoded)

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

	codec := NewCodec(customDefs)

	txBlob, err := codec.Encode(map[string]any{
		"TransactionType": "SharedCustomType",
	})
	require.NoError(t, err)
	// Field header 0x12 (UInt16, nth=2 TransactionType) + uint16(250) = 0x00FA.
	require.Equal(t, "1200FA", txBlob)

	leBlob, err := codec.Encode(map[string]any{
		"LedgerEntryType": "SharedCustomType",
	})
	require.NoError(t, err)
	// Field header 0x11 (UInt16, nth=1 LedgerEntryType) + uint16(200) = 0x00C8.
	require.Equal(t, "1100C8", leBlob)

	decodedTx, err := codec.Decode(txBlob)
	require.NoError(t, err)
	require.Equal(t, "SharedCustomType", decodedTx["TransactionType"])

	decodedLE, err := codec.Decode(leBlob)
	require.NoError(t, err)
	require.Equal(t, "SharedCustomType", decodedLE["LedgerEntryType"])
}

func TestCustomDefinitionsUNLModifyOverride(t *testing.T) {
	var raw map[string]any
	require.NoError(t, json.Unmarshal(definitions.DefaultDefinitionsJSON(), &raw))

	txTypes := raw["TRANSACTION_TYPES"].(map[string]any)
	txTypes["UNLModify"] = 250
	txTypes["CustomCode102Tx"] = 102

	encodedDefs, err := json.Marshal(raw)
	require.NoError(t, err)
	customDefs, err := definitions.LoadDefinitions(encodedDefs)
	require.NoError(t, err)

	codec := NewCodec(customDefs)

	// Remapped numeric UNLModify (250) must apply the zero-length Account override.
	unlBlob, err := codec.Encode(map[string]any{
		"TransactionType": uint16(250),
		"Account":         "",
	})
	require.NoError(t, err)
	decodedUNL, err := codec.Decode(unlBlob)
	require.NoError(t, err)
	require.Equal(t, map[string]any{
		"TransactionType": "UNLModify",
		"Account":         "",
	}, decodedUNL)

	// Custom transaction assigned code 102 must NOT inherit global UNLModify Account rules.
	const account = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
	customBlob, err := codec.Encode(map[string]any{
		"TransactionType": uint16(102),
		"Account":         account,
	})
	require.NoError(t, err)
	decodedCustom, err := codec.Decode(customBlob)
	require.NoError(t, err)
	require.Equal(t, map[string]any{
		"TransactionType": "CustomCode102Tx",
		"Account":         account,
	}, decodedCustom)

	// Custom transaction assigned code 102 must reject an empty Account like ordinary transactions.
	_, err = codec.Encode(map[string]any{
		"TransactionType": uint16(102),
		"Account":         "",
	})
	require.ErrorIs(t, err, addresscodec.ErrInvalidAddressFormat)
}

func TestCustomDefinitionsUInt8FieldScopedEnums(t *testing.T) {
	type namedResult string

	customDefs := buildCustomTestDefinitions(t, 250, 99, 210, 200)

	codec := NewCodec(customDefs)

	// TransactionResult accepts plain and named string enum values.
	blob, err := codec.Encode(map[string]any{
		"TransactionResult": namedResult("tecCUSTOM_ERR"),
	})
	require.NoError(t, err)
	decoded, err := codec.Decode(blob)
	require.NoError(t, err)
	require.Equal(t, "tecCUSTOM_ERR", decoded["TransactionResult"])

	// Non-enum UInt8 fields reject transaction result strings instead of encoding them as codes.
	for _, fieldName := range []string{"UNLModifyDisabling", "TickSize"} {
		t.Run(fieldName, func(t *testing.T) {
			_, err := codec.Encode(map[string]any{
				fieldName: "tecCUSTOM_ERR",
			})
			require.ErrorIs(t, err, types.ErrInvalidUInt8Type)
			require.Contains(t, err.Error(), fieldName)
		})
	}
}

func TestCustomDefinitionsDecodeEnumTypeMismatchDoesNotPanic(t *testing.T) {
	tests := []struct {
		name      string
		fieldName string
		wireType  string
		typeCode  int32
		value     any
	}{
		{name: "TransactionType as UInt8", fieldName: "TransactionType", wireType: "UInt8", typeCode: 16, value: uint8(0)},
		{name: "TransactionType as UInt32", fieldName: "TransactionType", wireType: "UInt32", typeCode: 2, value: uint32(0)},
		{name: "TransactionResult as UInt16", fieldName: "TransactionResult", wireType: "UInt16", typeCode: 1, value: uint16(0)},
		{name: "TransactionResult as UInt32", fieldName: "TransactionResult", wireType: "UInt32", typeCode: 2, value: uint32(0)},
		{name: "LedgerEntryType as UInt8", fieldName: "LedgerEntryType", wireType: "UInt8", typeCode: 16, value: uint8(97)},
		{name: "LedgerEntryType as UInt32", fieldName: "LedgerEntryType", wireType: "UInt32", typeCode: 2, value: uint32(97)},
		{name: "PermissionValue as UInt16", fieldName: "PermissionValue", wireType: "UInt16", typeCode: 1, value: uint16(1)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw := map[string]any{
				"TYPES": map[string]int32{
					"UInt8":  16,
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
			_, err = definitions.LoadDefinitions(encodedDefs)
			require.ErrorIs(t, err, definitions.ErrInvalidDefinitions)

			// Defense in depth: even a hand-constructed Definitions bypassing LoadDefinitions
			// must reject mismatched wire types on decode with ErrUnexpectedEnumValueType.
			header := definitions.FieldHeader{TypeCode: tc.typeCode, FieldCode: 1}
			handBuiltDefs := &definitions.Definitions{
				Types:              map[string]int32{"UInt8": 16, "UInt16": 1, "UInt32": 2},
				LedgerEntryTypes:   map[string]int32{"AccountRoot": 97},
				TransactionResults: map[string]int32{"tesSUCCESS": 0},
				TransactionTypes:   map[string]int32{"Payment": 0},
				Fields: map[string]*definitions.FieldInstance{
					tc.fieldName: {
						FieldName: tc.fieldName,
						FieldInfo: &definitions.FieldInfo{
							Nth:            1,
							IsVLEncoded:    false,
							IsSerialized:   true,
							IsSigningField: true,
							Type:           tc.wireType,
						},
						FieldHeader: &header,
						Ordinal:     tc.typeCode<<16 | 1,
					},
				},
				FieldIDNameMap: map[definitions.FieldHeader]string{
					header: tc.fieldName,
				},
			}

			handCodec := NewCodec(handBuiltDefs)
			blob, err := handCodec.Encode(map[string]any{tc.fieldName: tc.value})
			require.NoError(t, err)

			var decoded map[string]any
			require.NotPanics(t, func() {
				decoded, err = handCodec.Decode(blob)
			})
			require.ErrorIs(t, err, types.ErrUnexpectedEnumValueType)
			require.Nil(t, decoded)
		})
	}
}

func TestCustomDefinitionsRemappedContainerMarkersRoundTrip(t *testing.T) {
	var raw map[string]any
	require.NoError(t, json.Unmarshal(definitions.DefaultDefinitionsJSON(), &raw))

	typesMap := raw["TYPES"].(map[string]any)
	typesMap["STArray"] = 28
	typesMap["STObject"] = 29

	encodedDefs, err := json.Marshal(raw)
	require.NoError(t, err)
	customDefs, err := definitions.LoadDefinitions(encodedDefs)
	require.NoError(t, err)

	tests := []struct {
		name string
		tx   map[string]any
	}{
		{
			name: "empty STArray",
			tx: map[string]any{
				"TransactionType": "Payment",
				"Memos":           []any{},
			},
		},
		{
			name: "STArray with nested STObject",
			tx: map[string]any{
				"TransactionType": "Payment",
				"Memos": []any{
					map[string]any{
						"Memo": map[string]any{
							"MemoData": "68656C6C6F",
						},
					},
				},
			},
		},
	}

	codec := NewCodec(customDefs)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			blob, err := codec.Encode(tc.tx)
			require.NoError(t, err)
			// Must emit custom 2-byte ArrayEndMarker (011C), not hardcoded F1.
			require.True(t, strings.HasSuffix(blob, "011C"), "expected custom ArrayEndMarker 011C in %s", blob)

			decoded, err := codec.Decode(blob)
			require.NoError(t, err)
			require.Equal(t, tc.tx, decoded)
		})
	}
}

func TestCustomDefinitionsSigningHelpers(t *testing.T) {
	customDefs := buildCustomTestDefinitions(t, 250, 99, 210, 200)
	const signer = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
	_, signerAccountID, err := addresscodec.DecodeClassicAddressToAccountID(signer)
	require.NoError(t, err)
	signerSuffix := hexutil.EncodeToUpperHex(signerAccountID)

	tx := map[string]any{
		"TransactionType":  "CustomSidechainTx",
		"Account":          signer,
		"Fee":              "10",
		"Sequence":         uint32(1),
		"CustomTag":        uint32(42),
		"CustomNonSigning": uint32(7),
	}

	codec := NewCodec(customDefs)
	assertSigningPayload := func(t *testing.T, payloadHex string, wantPrefix uint32, wantSuffix string) {
		t.Helper()
		wantPrefixHex := fmt.Sprintf("%08X", wantPrefix)
		require.True(t, strings.HasPrefix(payloadHex, wantPrefixHex), "expected prefix %s in %s", wantPrefixHex, payloadHex)
		require.True(t, strings.HasSuffix(payloadHex, wantSuffix), "expected suffix %s in %s", wantSuffix, payloadHex)
		bodyHex := payloadHex[len(wantPrefixHex) : len(payloadHex)-len(wantSuffix)]
		decoded, err := codec.Decode(bodyHex)
		require.NoError(t, err)
		require.Equal(t, "CustomSidechainTx", decoded["TransactionType"])
		require.Equal(t, uint32(42), decoded["CustomTag"])
		require.NotContains(t, decoded, "CustomNonSigning")
	}

	signingHex, err := codec.EncodeForSigning(tx)
	require.NoError(t, err)
	assertSigningPayload(t, signingHex, TxSigningPrefix, "")

	multiHex, err := codec.EncodeForMultisigning(tx, signer)
	require.NoError(t, err)
	assertSigningPayload(t, multiHex, txMultiSigPrefix, signerSuffix)

	cpHex, err := codec.EncodeForSigningCounterparty(tx)
	require.NoError(t, err)
	assertSigningPayload(t, cpHex, counterpartySigPrefix, "")

	cpMultiHex, err := codec.EncodeForMultisigningCounterparty(tx, signer)
	require.NoError(t, err)
	assertSigningPayload(t, cpMultiHex, counterpartyMultiSigPrefix, signerSuffix)

	spHex, err := codec.EncodeForSigningSponsor(tx)
	require.NoError(t, err)
	assertSigningPayload(t, spHex, sponsorSigPrefix, "")

	spMultiHex, err := codec.EncodeForMultisigningSponsor(tx, signer)
	require.NoError(t, err)
	assertSigningPayload(t, spMultiHex, sponsorMultiSigPrefix, signerSuffix)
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

	nilCodec := NewCodec(nil)
	gotNil, err := nilCodec.Encode(tx)
	require.NoError(t, err)
	require.Equal(t, want, gotNil)

	gotZero, err := (&Codec{}).Encode(tx)
	require.NoError(t, err)
	require.Equal(t, want, gotZero)

	var typedNilCodec *Codec
	gotTypedNil, err := typedNilCodec.Encode(tx)
	require.NoError(t, err)
	require.Equal(t, want, gotTypedNil)

	decodedNil, err := nilCodec.Decode(want)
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
		codecA := NewCodec(defsA)
		for i := range 25 {
			tx := customTx(uint32(i + 1))
			blob, err := codecA.Encode(tx)
			require.NoError(t, err)
			decoded, err := codecA.Decode(blob)
			require.NoError(t, err)
			require.Equal(t, tx, decoded)
		}
	})

	t.Run("custom B", func(t *testing.T) {
		t.Parallel()
		codecB := NewCodec(defsB)
		for i := range 25 {
			tx := customTx(uint32(i + 100))
			blob, err := codecB.Encode(tx)
			require.NoError(t, err)
			decoded, err := codecB.Decode(blob)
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
