package transaction

import (
	"strings"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestParseNFTokenID(t *testing.T) {
	tests := []struct {
		name      string
		nftokenID string
		want      NFTokenIDInfo
		wantErr   error
	}{
		{
			name:      "pass - valid NFTokenID",
			nftokenID: "000B0539C35B55AA096BA6D87A6E6C965A6534150DC56E5E12C5D09E0000000C",
			want: NFTokenIDInfo{
				NFTokenID:      "000B0539C35B55AA096BA6D87A6E6C965A6534150DC56E5E12C5D09E0000000C",
				Flags:          11,
				TransferFee:    1337,
				Issuer:         types.Address("rJoxBSzpXhPtAuqFmqxQtGKjA13jUJWthE"),
				Taxon:          1337,
				ScrambledTaxon: 314953886,
				Sequence:       12,
			},
		},
		{
			name:      "pass - valid NFTokenID with big taxon",
			nftokenID: "000000005EC8BC31F0415E5DD4A8AAAC3718249F8F27323C2EEE87B80000001E",
			want: NFTokenIDInfo{
				NFTokenID:      "000000005EC8BC31F0415E5DD4A8AAAC3718249F8F27323C2EEE87B80000001E",
				Flags:          0,
				TransferFee:    0,
				Issuer:         types.Address("r9ewzMXVRAD9CjZQ6LTQ4P21vUUucDuqd4"),
				Taxon:          2147483649,
				ScrambledTaxon: 0x2EEE87B8,
				Sequence:       30,
			},
		},
		{
			name:      "pass - valid NFTokenID with big sequence",
			nftokenID: "00081388BE9E48FA0E6C95A3E970EB9503E3D3967E8DF95041FED82604D933AB",
			want: NFTokenIDInfo{
				NFTokenID:      "00081388BE9E48FA0E6C95A3E970EB9503E3D3967E8DF95041FED82604D933AB",
				Flags:          8,
				TransferFee:    5000,
				Issuer:         types.Address("rJ4urHeGPr69TsC9TY9u8N965AdD7S3XEY"),
				Taxon:          96,
				ScrambledTaxon: 0x41FED826,
				Sequence:       81343403,
			},
		},
		{
			name:      "fail - short NFTokenID",
			nftokenID: "ABCD",
			wantErr:   ErrInvalidNFTokenID,
		},
		{
			name:      "fail - non-hex NFTokenID",
			nftokenID: "ZZZZ0539C35B55AA096BA6D87A6E6C965A6534150DC56E5E12C5D09E0000000C",
			wantErr:   ErrInvalidNFTokenID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseNFTokenID(tt.nftokenID)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Zero(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func makeNFTokenEntry(id string) map[string]any {
	return map[string]any{
		"NFToken": map[string]any{
			"NFTokenID": id,
		},
	}
}

func TestGetNFTokenID(t *testing.T) {
	const (
		existingID1 = "00081388DC1AB4937C899037B2FDFC3CB20F6F64E73120BB1AD9556900000225"
		existingID2 = "00081388DC1AB4937C899037B2FDFC3CB20F6F64E73120BB1EF9501C0000021A"
		mintedID1   = "00081388DC1AB4937C899037B2FDFC3CB20F6F64E73120BB5F8AA66A00000228"
		mintedID2   = "0008125CBE4B401B2F62ED35CC67362165AA813CCA06316FFA766254000003EE"
		thirdPageID = "00081388DC1AB4937C899037B2FDFC3CB20F6F64E73120BB9999999900000001"
	)

	tests := []struct {
		name    string
		meta    *TxObjMeta
		want    string
		wantErr error
	}{
		{
			name: "pass - newly created NFTokenPage",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						CreatedNode: &CreatedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							NewFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(mintedID1)},
							},
						},
					},
				},
			},
			want: mintedID1,
		},
		{
			name: "pass - programmatic []map[string]any NFTokens slice",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						ModifiedNode: &ModifiedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							PreviousFields: ledger.FlatLedgerObject{
								"NFTokens": []map[string]any{makeNFTokenEntry(existingID1)},
							},
							FinalFields: ledger.FlatLedgerObject{
								"NFTokens": []map[string]any{makeNFTokenEntry(existingID1), makeNFTokenEntry(mintedID1)},
							},
						},
					},
				},
			},
			want: mintedID1,
		},
		{
			name: "pass - modified NFTokenPage with added token",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						ModifiedNode: &ModifiedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							PreviousFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(existingID1), makeNFTokenEntry(existingID2)},
							},
							FinalFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(existingID1), makeNFTokenEntry(existingID2), makeNFTokenEntry(mintedID1)},
							},
						},
					},
				},
			},
			want: mintedID1,
		},
		{
			name: "pass - page split skips modified third page with unchanged NFTokens",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						// Third page only updated NextPageMin; PreviousFields has no NFTokens.
						ModifiedNode: &ModifiedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							PreviousFields: ledger.FlatLedgerObject{
								"NextPageMin": "0000000000000000000000000000000000000000000000000000000000000001",
							},
							FinalFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(thirdPageID)},
							},
						},
					},
					{
						CreatedNode: &CreatedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							NewFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(existingID2), makeNFTokenEntry(mintedID2)},
							},
						},
					},
					{
						ModifiedNode: &ModifiedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							PreviousFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(existingID1), makeNFTokenEntry(existingID2)},
							},
							FinalFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(existingID1)},
							},
						},
					},
				},
			},
			want: mintedID2,
		},
		{
			name: "pass - case-insensitive comparison ignores pre-existing lowercase ID",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						ModifiedNode: &ModifiedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							PreviousFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(strings.ToLower(existingID1))},
							},
							FinalFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(existingID1), makeNFTokenEntry(strings.ToLower(mintedID1))},
							},
						},
					},
				},
			},
			want: mintedID1,
		},
		{
			name: "pass - named NFTokenID string type",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						CreatedNode: &CreatedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							NewFields: ledger.FlatLedgerObject{
								"NFTokens": []any{
									map[string]any{
										"NFToken": map[string]any{
											"NFTokenID": types.NFTokenID(mintedID1),
										},
									},
								},
							},
						},
					},
				},
			},
			want: mintedID1,
		},
		{
			name: "pass - ledger.FlatLedgerObject wrapper slice",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						CreatedNode: &CreatedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							NewFields: ledger.FlatLedgerObject{
								"NFTokens": []ledger.FlatLedgerObject{
									{
										"NFToken": ledger.FlatLedgerObject{
											"NFTokenID": mintedID1,
										},
									},
								},
							},
						},
					},
				},
			},
			want: mintedID1,
		},
		{
			name: "pass - typed []ledger.NFToken slice",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						CreatedNode: &CreatedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							NewFields: ledger.FlatLedgerObject{
								"NFTokens": []ledger.NFToken{
									{NFTokenID: types.NFTokenID(mintedID1)},
								},
							},
						},
					},
				},
			},
			want: mintedID1,
		},
		{
			name: "pass - typed []ledger.NFTokenWrapper slice",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						CreatedNode: &CreatedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							NewFields: ledger.FlatLedgerObject{
								"NFTokens": []ledger.NFTokenWrapper{
									{NFToken: ledger.NFToken{NFTokenID: types.NFTokenID(mintedID1)}},
								},
							},
						},
					},
				},
			},
			want: mintedID1,
		},
		{
			name: "fail - empty TransactionResult rejected",
			meta: &TxObjMeta{
				AffectedNodes: []AffectedNode{
					{
						CreatedNode: &CreatedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							NewFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(mintedID1)},
							},
						},
					},
				},
			},
			wantErr: ErrInvalidNFTokenMintMeta,
		},
		{
			name: "fail - non-tesSUCCESS TransactionResult rejected",
			meta: &TxObjMeta{
				TransactionResult: "tecFAILED_PROCESSING",
				AffectedNodes: []AffectedNode{
					{
						CreatedNode: &CreatedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							NewFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(mintedID1)},
							},
						},
					},
				},
			},
			wantErr: ErrNFTokenIDNotFound,
		},
		{
			name: "fail - NFTokenBurn page merge with DeletedNode does not report surviving token",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						DeletedNode: &DeletedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							FinalFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(existingID2), makeNFTokenEntry(thirdPageID)},
							},
						},
					},
					{
						ModifiedNode: &ModifiedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							PreviousFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(existingID1)},
							},
							FinalFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(existingID1), makeNFTokenEntry(existingID2)},
							},
						},
					},
				},
			},
			wantErr: ErrNFTokenIDNotFound,
		},
		{
			name: "fail - replacement-only modified NFTokenPage without net mint",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						ModifiedNode: &ModifiedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							PreviousFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(existingID1)},
							},
							FinalFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry(mintedID1)},
							},
						},
					},
				},
			},
			wantErr: ErrNFTokenIDNotFound,
		},
		{
			name: "fail - ambiguous CreatedNode with multiple distinct new NFTokenIDs",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						CreatedNode: &CreatedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							NewFields: ledger.FlatLedgerObject{
								"NFTokens": []any{
									makeNFTokenEntry(mintedID1),
									makeNFTokenEntry(existingID1),
								},
							},
						},
					},
				},
			},
			wantErr: ErrNFTokenIDNotFound,
		},
		{
			name: "fail - malformed short NFTokenID in CreatedNode is ignored",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						CreatedNode: &CreatedNode{
							LedgerEntryType: ledger.NFTokenPageEntry,
							NewFields: ledger.FlatLedgerObject{
								"NFTokens": []any{makeNFTokenEntry("ABCD")},
							},
						},
					},
				},
			},
			wantErr: ErrNFTokenIDNotFound,
		},
		{
			name:    "fail - nil meta",
			meta:    nil,
			wantErr: ErrInvalidNFTokenMintMeta,
		},
		{
			name:    "fail - nil AffectedNodes",
			meta:    &TxObjMeta{},
			wantErr: ErrInvalidNFTokenMintMeta,
		},
		{
			name: "fail - no NFTokenPage nodes",
			meta: &TxObjMeta{
				TransactionResult: "tesSUCCESS",
				AffectedNodes: []AffectedNode{
					{
						ModifiedNode: &ModifiedNode{
							LedgerEntryType: ledger.AccountRootEntry,
						},
					},
				},
			},
			wantErr: ErrNFTokenIDNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetNFTokenID(tt.meta)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestGetNFTokenIDFromBlob(t *testing.T) {
	const (
		existingID1 = "00081388DC1AB4937C899037B2FDFC3CB20F6F64E73120BB1AD9556900000225"
		existingID2 = "00081388DC1AB4937C899037B2FDFC3CB20F6F64E73120BB1EF9501C0000021A"
		mintedID    = "00081388DC1AB4937C899037B2FDFC3CB20F6F64E73120BB5F8AA66A00000228"
	)

	mintMetaMap := map[string]any{
		"AffectedNodes": []any{
			map[string]any{
				"CreatedNode": map[string]any{
					"LedgerEntryType": "NFTokenPage",
					"LedgerIndex":     "DC1AB4937C899037B2FDFC3CB20F6F64E73120BBFFFFFFFFFFFFFFFFFFFFFFFF",
					"NewFields": map[string]any{
						"NFTokens": []any{makeNFTokenEntry(mintedID)},
					},
				},
			},
		},
		"TransactionIndex":  uint32(0),
		"TransactionResult": "tesSUCCESS",
	}

	mintBlob, err := binarycodec.Encode(mintMetaMap)
	require.NoError(t, err)

	got, err := GetNFTokenIDFromBlob(mintBlob)
	require.NoError(t, err)
	require.Equal(t, mintedID, got)

	// Truncating trailing TransactionResult (031000 = tesSUCCESS) must fail validation.
	require.True(t, strings.HasSuffix(mintBlob, "031000"))
	truncatedBlob := strings.TrimSuffix(mintBlob, "031000")
	got, err = GetNFTokenIDFromBlob(truncatedBlob)
	require.ErrorIs(t, err, ErrInvalidNFTokenMintMeta)
	require.Empty(t, got)

	// Non-tesSUCCESS metadata blob must not report a minted NFTokenID.
	failedMetaMap := map[string]any{
		"AffectedNodes":     mintMetaMap["AffectedNodes"],
		"TransactionIndex":  uint32(0),
		"TransactionResult": "tecFAILED_PROCESSING",
	}
	failedBlob, err := binarycodec.Encode(failedMetaMap)
	require.NoError(t, err)
	got, err = GetNFTokenIDFromBlob(failedBlob)
	require.ErrorIs(t, err, ErrNFTokenIDNotFound)
	require.Empty(t, got)

	// Appending a duplicate tesSUCCESS TransactionResult (031000) to failed metadata must fail.
	got, err = GetNFTokenIDFromBlob(failedBlob + "031000")
	require.ErrorIs(t, err, ErrInvalidNFTokenMintMeta)
	require.Empty(t, got)

	// Appending a top-level ObjectEndMarker and trailing data (E1FF) must fail.
	got, err = GetNFTokenIDFromBlob(mintBlob + "E1FF")
	require.ErrorIs(t, err, ErrInvalidNFTokenMintMeta)
	require.Empty(t, got)

	burnMergeMetaMap := map[string]any{
		"AffectedNodes": []any{
			map[string]any{
				"DeletedNode": map[string]any{
					"LedgerEntryType": "NFTokenPage",
					"LedgerIndex":     "DC1AB4937C899037B2FDFC3CB20F6F64E73120BB000000000000000000000001",
					"FinalFields": map[string]any{
						"NFTokens": []any{makeNFTokenEntry(existingID2), makeNFTokenEntry(mintedID)},
					},
				},
			},
			map[string]any{
				"ModifiedNode": map[string]any{
					"LedgerEntryType": "NFTokenPage",
					"LedgerIndex":     "DC1AB4937C899037B2FDFC3CB20F6F64E73120BBFFFFFFFFFFFFFFFFFFFFFFFF",
					"PreviousFields": map[string]any{
						"NFTokens": []any{makeNFTokenEntry(existingID1)},
					},
					"FinalFields": map[string]any{
						"NFTokens": []any{makeNFTokenEntry(existingID1), makeNFTokenEntry(existingID2)},
					},
				},
			},
		},
		"TransactionIndex":  uint32(0),
		"TransactionResult": "tesSUCCESS",
	}

	burnMergeBlob, err := binarycodec.Encode(burnMergeMetaMap)
	require.NoError(t, err)

	got, err = GetNFTokenIDFromBlob(burnMergeBlob)
	require.ErrorIs(t, err, ErrNFTokenIDNotFound)
	require.Empty(t, got)

	replacementMetaMap := map[string]any{
		"AffectedNodes": []any{
			map[string]any{
				"ModifiedNode": map[string]any{
					"LedgerEntryType": "NFTokenPage",
					"LedgerIndex":     "DC1AB4937C899037B2FDFC3CB20F6F64E73120BBFFFFFFFFFFFFFFFFFFFFFFFF",
					"PreviousFields": map[string]any{
						"NFTokens": []any{makeNFTokenEntry(existingID1)},
					},
					"FinalFields": map[string]any{
						"NFTokens": []any{makeNFTokenEntry(mintedID)},
					},
				},
			},
		},
		"TransactionIndex":  uint32(0),
		"TransactionResult": "tesSUCCESS",
	}

	replacementBlob, err := binarycodec.Encode(replacementMetaMap)
	require.NoError(t, err)

	got, err = GetNFTokenIDFromBlob(replacementBlob)
	require.ErrorIs(t, err, ErrNFTokenIDNotFound)
	require.Empty(t, got)

	_, err = GetNFTokenIDFromBlob("INVALID_HEX")
	require.ErrorIs(t, err, ErrInvalidNFTokenMintMeta)
}
