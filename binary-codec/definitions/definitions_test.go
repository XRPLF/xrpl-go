package definitions

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadDefinitions(t *testing.T) {
	loadDefinitions()
	require.Equal(t, int32(-1), definitions.Types["Done"])
	require.Equal(t, int32(4), definitions.Types["Hash128"])
	require.Equal(t, int32(22), definitions.Types["Hash384"])
	require.Equal(t, int32(23), definitions.Types["Hash512"])
	require.Equal(t, int32(97), definitions.LedgerEntryTypes["AccountRoot"])
	require.Equal(t, int32(144), definitions.LedgerEntryTypes["Sponsorship"])
	require.NotEmpty(t, definitions.LedgerEntryFormats)
	require.Contains(t, definitions.LedgerEntryFormats["common"], FormatField{Name: "LedgerEntryType", Optionality: SOERequired})
	require.Contains(t, definitions.LedgerEntryFormats["AccountRoot"], FormatField{Name: "Account", Optionality: SOERequired})
	require.Contains(t, definitions.LedgerEntryFormats["AccountRoot"], FormatField{Name: "Domain", Optionality: SOEOptional})
	require.Contains(t, definitions.LedgerEntryFormats["AccountRoot"], FormatField{Name: "MintedNFTokens", Optionality: SOEDefault})
	require.Equal(t, int32(-399), definitions.TransactionResults["telLOCAL_ERROR"])
	require.Equal(t, int32(-249), definitions.TransactionResults["temBAD_MPT"])
	require.Equal(t, int32(-248), definitions.TransactionResults["temBAD_CIPHERTEXT"])
	require.Equal(t, int32(199), definitions.TransactionResults["tecBAD_PROOF"])
	require.Equal(t, int32(-84), definitions.TransactionResults["terLOCKED"])
	require.Equal(t, int32(-83), definitions.TransactionResults["terNO_PERMISSION"])
	require.Equal(t, int32(1), definitions.TransactionTypes["EscrowCreate"])
	require.Equal(t, int32(91), definitions.TransactionTypes["SponsorshipSet"])
	require.Equal(t, &FieldInfo{Nth: 0, IsVLEncoded: false, IsSerialized: true, IsSigningField: true, Type: "Unknown"}, definitions.Fields["Generic"].FieldInfo)
	require.Equal(t, &FieldInfo{Nth: 28, IsVLEncoded: false, IsSerialized: true, IsSigningField: true, Type: "Hash256"}, definitions.Fields["NFTokenBuyOffer"].FieldInfo)
	require.Equal(t, &FieldInfo{Nth: 16, IsVLEncoded: false, IsSerialized: true, IsSigningField: true, Type: "UInt8"}, definitions.Fields["TickSize"].FieldInfo)
	require.Equal(t, &FieldHeader{TypeCode: 2, FieldCode: 4}, definitions.Fields["Sequence"].FieldHeader)
	require.Equal(t, &FieldHeader{TypeCode: 18, FieldCode: 1}, definitions.Fields["Paths"].FieldHeader)
	require.Equal(t, &FieldHeader{TypeCode: 2, FieldCode: 33}, definitions.Fields["SetFlag"].FieldHeader)
	require.Equal(t, &FieldHeader{TypeCode: 16, FieldCode: 16}, definitions.Fields["TickSize"].FieldHeader)
	require.Equal(t, "UInt32", definitions.Fields["TransferRate"].Type)
	require.Equal(t, "Sequence", definitions.FieldIDNameMap[FieldHeader{TypeCode: 2, FieldCode: 4}])
	require.Equal(t, "OfferSequence", definitions.FieldIDNameMap[FieldHeader{TypeCode: 2, FieldCode: 25}])
	require.Equal(t, "NFTokenSellOffer", definitions.FieldIDNameMap[FieldHeader{TypeCode: 5, FieldCode: 29}])
	require.Equal(t, int32(131076), definitions.Fields["Sequence"].Ordinal)
	require.Equal(t, int32(131097), definitions.Fields["OfferSequence"].Ordinal)
	require.Equal(t, int32(65537), definitions.GranularPermissions["TrustlineAuthorize"])
	require.Equal(t, int32(1), definitions.DelegatablePermissions["Payment"])
	require.Equal(t, uint32(0x80000000), definitions.TransactionFlags["universal"]["tfFullyCanonicalSig"])
	require.Equal(t, uint32(0x40000000), definitions.TransactionFlags["universal"]["tfInnerBatchTxn"])
	require.Equal(t, uint32(0x00020000), definitions.TransactionFlags["Payment"]["tfPartialPayment"])
	require.Equal(t, uint32(0x00010000), definitions.TransactionFlags["EnableAmendment"]["tfGotMajority"])
	require.Equal(t, uint32(0x00800000), definitions.LedgerEntryFlags["AccountRoot"]["lsfDefaultRipple"])
	require.Equal(t, uint32(0x00000001), definitions.LedgerEntryFlags["MPTokenIssuance"]["lsfMPTLocked"])
	require.Equal(t, uint32(0x00010000), definitions.LedgerEntryFlags["Offer"]["lsfPassive"])

	fields := []struct {
		name    string
		info    *FieldInfo
		header  *FieldHeader
		ordinal int32
	}{
		{
			name:    "ImmutableFlags",
			info:    &FieldInfo{Nth: 53, IsVLEncoded: false, IsSerialized: true, IsSigningField: true, Type: "UInt32"},
			header:  &FieldHeader{TypeCode: 2, FieldCode: 53},
			ordinal: 131125,
		},
		{
			name:    "ReferenceHolding",
			info:    &FieldInfo{Nth: 39, IsVLEncoded: false, IsSerialized: true, IsSigningField: true, Type: "Hash256"},
			header:  &FieldHeader{TypeCode: 5, FieldCode: 39},
			ordinal: 327719,
		},
		{
			name:    "TakerPaysMPT",
			info:    &FieldInfo{Nth: 3, IsVLEncoded: false, IsSerialized: true, IsSigningField: true, Type: "Hash192"},
			header:  &FieldHeader{TypeCode: 21, FieldCode: 3},
			ordinal: 1376259,
		},
		{
			name:    "TakerGetsMPT",
			info:    &FieldInfo{Nth: 4, IsVLEncoded: false, IsSerialized: true, IsSigningField: true, Type: "Hash192"},
			header:  &FieldHeader{TypeCode: 21, FieldCode: 4},
			ordinal: 1376260,
		},
		{
			name:    "BlindingFactor",
			info:    &FieldInfo{Nth: 40, IsVLEncoded: false, IsSerialized: true, IsSigningField: true, Type: "Hash256"},
			header:  &FieldHeader{TypeCode: 5, FieldCode: 40},
			ordinal: 327720,
		},
		{
			name:    "AmountCommitment",
			info:    &FieldInfo{Nth: 45, IsVLEncoded: true, IsSerialized: true, IsSigningField: true, Type: "Blob"},
			header:  &FieldHeader{TypeCode: 7, FieldCode: 45},
			ordinal: 458797,
		},
		{
			name:    "BalanceCommitment",
			info:    &FieldInfo{Nth: 46, IsVLEncoded: true, IsSerialized: true, IsSigningField: true, Type: "Blob"},
			header:  &FieldHeader{TypeCode: 7, FieldCode: 46},
			ordinal: 458798,
		},
		{
			name:    "ObjectID",
			info:    &FieldInfo{Nth: 41, IsVLEncoded: false, IsSerialized: true, IsSigningField: true, Type: "Hash256"},
			header:  &FieldHeader{TypeCode: 5, FieldCode: 41},
			ordinal: 327721,
		},
		{
			name:    "Sponsor",
			info:    &FieldInfo{Nth: 27, IsVLEncoded: true, IsSerialized: true, IsSigningField: true, Type: "AccountID"},
			header:  &FieldHeader{TypeCode: 8, FieldCode: 27},
			ordinal: 524315,
		},
	}
	for _, field := range fields {
		t.Run(field.name, func(t *testing.T) {
			require.Equal(t, field.info, definitions.Fields[field.name].FieldInfo)
			require.Equal(t, field.header, definitions.Fields[field.name].FieldHeader)
			require.Equal(t, field.ordinal, definitions.Fields[field.name].Ordinal)
		})
	}
}

// Helper functions to create and test ordinals.
// func CreateOrdinal(fh FieldHeader) int32 {
// 	return fh.TypeCode<<16 | fh.FieldCode
// }

// func TestCreateOrdinal(t *testing.T) {
// 	tt := []struct {
// 		description string
// 		input       FieldHeader
// 	}{
// 		{
// 			description: "test ordinal creation",
// 			input:       FieldHeader{TypeCode: 2, FieldCode: 25},
// 		},
// 	}

// 	for _, tc := range tt {
// 		t.Run(tc.description, func(t *testing.T) {
// 			fmt.Println("Ordinal:", CreateOrdinal(tc.input))
// 		})
// 	}
// }

// nolint
func BenchmarkLoadDefinitions(b *testing.B) {
	for i := 0; i < b.N; i++ {
		loadDefinitions()
	}
}

func TestGet(t *testing.T) {
	loadDefinitions()
	require.Equal(t, definitions, Get())
}

func TestLedgerEntryFormatsExplicitFields(t *testing.T) {
	var doc struct {
		LedgerEntryFormats map[string][]struct {
			Name        *string           `json:"name"`
			Optionality *FieldOptionality `json:"optionality"`
		} `json:"LEDGER_ENTRY_FORMATS"`
	}
	require.NoError(t, json.Unmarshal(docBytes, &doc))
	require.NotEmpty(t, doc.LedgerEntryFormats)

	for _, entryName := range slices.Sorted(maps.Keys(doc.LedgerEntryFormats)) {
		fields := doc.LedgerEntryFormats[entryName]
		require.NotEmpty(t, entryName)
		require.NotEmpty(t, fields, "%s has no format fields", entryName)
		for i, field := range fields {
			require.NotNil(t, field.Name, "%s[%d] missing name", entryName, i)
			require.NotEmpty(t, *field.Name, "%s[%d] empty name", entryName, i)
			require.NotNil(t, field.Optionality, "%s.%s missing optionality", entryName, *field.Name)
			require.GreaterOrEqual(t, *field.Optionality, SOERequired, "%s.%s optionality out of range", entryName, *field.Name)
			require.LessOrEqual(t, *field.Optionality, SOEDefault, "%s.%s optionality out of range", entryName, *field.Name)
		}
	}
}
