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

func TestLoadDefinitionsCustom(t *testing.T) {
	var raw map[string]any
	require.NoError(t, json.Unmarshal(DefaultDefinitionsJSON(), &raw))

	fields := raw["FIELDS"].([]any)
	fields = append(fields, []any{
		"CustomSidechainTag",
		map[string]any{
			"nth":            99,
			"isVLEncoded":    false,
			"isSerialized":   true,
			"isSigningField": true,
			"type":           "UInt32",
		},
	})
	raw["FIELDS"] = fields

	txTypes := raw["TRANSACTION_TYPES"].(map[string]any)
	txTypes["CustomSidechainTx"] = 250

	txResults := raw["TRANSACTION_RESULTS"].(map[string]any)
	txResults["tecCUSTOM_SIDECHAIN"] = 210

	ledgerTypes := raw["LEDGER_ENTRY_TYPES"].(map[string]any)
	ledgerTypes["CustomSidechainEntry"] = 200

	customJSON, err := json.Marshal(raw)
	require.NoError(t, err)

	customDefs, err := LoadDefinitions(customJSON)
	require.NoError(t, err)

	// Custom field lookup works both by name and by FieldHeader.
	fi, err := customDefs.GetFieldInstanceByFieldName("CustomSidechainTag")
	require.NoError(t, err)
	require.Equal(t, &FieldHeader{TypeCode: 2, FieldCode: 99}, fi.FieldHeader)

	fieldName, err := customDefs.GetFieldNameByFieldHeader(FieldHeader{TypeCode: 2, FieldCode: 99})
	require.NoError(t, err)
	require.Equal(t, "CustomSidechainTag", fieldName)

	// Custom enums and derived delegatable permissions are populated on customDefs.
	txCode, err := customDefs.GetTransactionTypeCodeByTransactionTypeName("CustomSidechainTx")
	require.NoError(t, err)
	require.Equal(t, int32(250), txCode)

	permVal, err := customDefs.GetDelegatablePermissionValueByName("CustomSidechainTx")
	require.NoError(t, err)
	require.Equal(t, int32(251), permVal)

	resCode, err := customDefs.GetTransactionResultTypeCodeByTransactionResultName("tecCUSTOM_SIDECHAIN")
	require.NoError(t, err)
	require.Equal(t, int32(210), resCode)

	leCode, err := customDefs.GetLedgerEntryTypeCodeByLedgerEntryTypeName("CustomSidechainEntry")
	require.NoError(t, err)
	require.Equal(t, int32(200), leCode)

	// Default singleton must remain untouched.
	_, err = Get().GetFieldInstanceByFieldName("CustomSidechainTag")
	require.Error(t, err)
	_, err = Get().GetFieldNameByFieldHeader(FieldHeader{TypeCode: 2, FieldCode: 99})
	require.Error(t, err)
	_, err = Get().GetTransactionTypeCodeByTransactionTypeName("CustomSidechainTx")
	require.Error(t, err)

	// High-level non-serialized types (>= 10000, <= math.MaxInt16) are accepted for forward compatibility.
	raw["TYPES"].(map[string]any)["FutureContainer"] = 10005
	raw["FIELDS"] = append(raw["FIELDS"].([]any), []any{
		"FutureContainerField",
		map[string]any{
			"nth":            1,
			"isVLEncoded":    false,
			"isSerialized":   false,
			"isSigningField": false,
			"type":           "FutureContainer",
		},
	})
	futureJSON, err := json.Marshal(raw)
	require.NoError(t, err)
	futureDefs, err := LoadDefinitions(futureJSON)
	require.NoError(t, err)
	typeCode, err := futureDefs.GetTypeCodeByTypeName("FutureContainer")
	require.NoError(t, err)
	require.Equal(t, int32(10005), typeCode)
}

func TestLoadDefinitionsErrors(t *testing.T) {
	const validMin = `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty input", input: ""},
		{name: "whitespace only", input: "   \n\t "},
		{name: "invalid JSON", input: "{not json"},
		{name: "trailing JSON garbage", input: validMin + " trailing"},
		{name: "trailing second JSON object", input: validMin + ` {"extra":1}`},
		{name: "missing TYPES", input: `{"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "missing LEDGER_ENTRY_TYPES", input: `{"TYPES":{"UInt32":2},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "missing TRANSACTION_RESULTS", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "missing TRANSACTION_TYPES", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "missing FIELDS", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0}}`},
		{name: "malformed field tuple length", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["OnlyName"]]}`},
		{name: "empty field name", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "non-map field info", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence","bad"]]}`},
		{name: "missing field nth", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "unknown field type", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"NoSuchType"}]]}`},
		{name: "duplicate transaction type code", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0,"PaymentAlias":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "duplicate transaction result code", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0,"tesALIAS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "duplicate ledger entry type code", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97,"Alias":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "duplicate field name", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}],["Sequence",{"nth":5,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "duplicate field header", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}],["OtherSeq",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "serialized field nth out of wire range", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["BadField",{"nth":256,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "serialized Generic with nth out of wire range", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Generic",{"nth":256,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "serialized Generic with Unknown type and nonzero nth", input: `{"TYPES":{"Unknown":-2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Generic",{"nth":1,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"Unknown"}]]}`},
		{name: "serialized field nth zero", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["BadField",{"nth":0,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "transaction type code out of uint16 range", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"TooBig":65536},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "transaction result code out of range", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tecTOO_BIG":256},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "type code out of wire range", input: `{"TYPES":{"CustomType":300},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"CustomType"}]]}`},
		{name: "high-level type marked serialized", input: `{"TYPES":{"FutureContainer":10005},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["FutureField",{"nth":1,"isVLEncoded":false,"isSerialized":true,"isSigningField":false,"type":"FutureContainer"}]]}`},
		{name: "high-level type code overflows int16 ordinal", input: `{"TYPES":{"TooHighType":32768},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["FutureField",{"nth":1,"isVLEncoded":false,"isSerialized":false,"isSigningField":false,"type":"TooHighType"}]]}`},
		{name: "null enum value in TRANSACTION_TYPES", input: `{"TYPES":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Transfer":null},"FIELDS":[["TransactionType",{"nth":2,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt16"}]]}`},
		{name: "quoted enum value in TRANSACTION_TYPES", input: `{"TYPES":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Transfer":"3"},"FIELDS":[["TransactionType",{"nth":2,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt16"}]]}`},
		{name: "float enum value in TRANSACTION_TYPES", input: `{"TYPES":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Transfer":1.5},"FIELDS":[["TransactionType",{"nth":2,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt16"}]]}`},
		{name: "boolean enum value in TYPES", input: `{"TYPES":{"UInt32":true},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "duplicate enum key in TRANSACTION_TYPES", input: `{"TYPES":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Transfer":0,"Other":1,"Transfer":5},"FIELDS":[["TransactionType",{"nth":2,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt16"}]]}`},
		{name: "duplicate top-level TRANSACTION_TYPES section", input: `{"TYPES":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Transfer":222},"FIELDS":[["TransactionType",{"nth":2,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt16"}]],"TRANSACTION_TYPES":{"Transfer":0}}`},
		{name: "wrong-case top-level section name ignored", input: `{"types":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Transfer":222},"FIELDS":[["TransactionType",{"nth":2,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt16"}]]}`},
		{name: "duplicate key in LEDGER_ENTRY_FORMATS", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"LEDGER_ENTRY_FORMATS":{"AccountRoot":[{"name":"Account","optionality":0}],"AccountRoot":[{"name":"Balance","optionality":0}]},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "duplicate field nth attribute", input: `{"TYPES":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Transfer":222},"FIELDS":[["TransactionType",{"nth":2,"nth":1,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt16"}]]}`},
		{name: "duplicate field isSigningField attribute", input: `{"TYPES":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Transfer":222},"FIELDS":[["TransactionType",{"nth":2,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"isSigningField":false,"type":"UInt16"}]]}`},
		{name: "wrong-case field attribute name ignored", input: `{"TYPES":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Transfer":222},"FIELDS":[["TransactionType",{"nth":2,"isVLEncoded":false,"isSerialized":true,"issigningfield":true,"type":"UInt16"}]]}`},
		{name: "null enum section", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":null,"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
		{name: "missing ObjectEndMarker for serialized STObject", input: `{"TYPES":{"STObject":14},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Memo",{"nth":10,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"STObject"}]]}`},
		{name: "missing ArrayEndMarker for serialized STArray", input: `{"TYPES":{"STArray":15},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["Memos",{"nth":9,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"STArray"}]]}`},
		{name: "ObjectEndMarker wrong nth", input: `{"TYPES":{"STObject":14},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["ObjectEndMarker",{"nth":2,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"STObject"}]]}`},
		{name: "ArrayEndMarker wrong type", input: `{"TYPES":{"STObject":14,"STArray":15},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["ArrayEndMarker",{"nth":1,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"STObject"}]]}`},
		{name: "TransactionType wrong wire type UInt8", input: `{"TYPES":{"UInt8":16},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["TransactionType",{"nth":2,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt8"}]]}`},
		{name: "LedgerEntryType wrong wire type UInt8", input: `{"TYPES":{"UInt8":16},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["LedgerEntryType",{"nth":1,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt8"}]]}`},
		{name: "TransactionResult wrong wire type UInt16", input: `{"TYPES":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["TransactionResult",{"nth":3,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt16"}]]}`},
		{name: "PermissionValue wrong wire type UInt16", input: `{"TYPES":{"UInt16":1},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0},"FIELDS":[["PermissionValue",{"nth":1,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt16"}]]}`},
		{name: "transaction type conflicts with granular permission", input: `{"TYPES":{"UInt32":2},"LEDGER_ENTRY_TYPES":{"AccountRoot":97},"TRANSACTION_RESULTS":{"tesSUCCESS":0},"TRANSACTION_TYPES":{"Payment":0,"TrustlineAuthorize":250},"FIELDS":[["Sequence",{"nth":4,"isVLEncoded":false,"isSerialized":true,"isSigningField":true,"type":"UInt32"}]]}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var defs *Definitions
			var err error
			require.NotPanics(t, func() {
				defs, err = LoadDefinitions([]byte(tc.input))
			})
			require.Nil(t, defs)
			require.ErrorIs(t, err, ErrInvalidDefinitions)
		})
	}

	t.Run("genuine numeric zero in enum map succeeds", func(t *testing.T) {
		defs, err := LoadDefinitions([]byte(validMin))
		require.NoError(t, err)
		require.Equal(t, int32(0), defs.TransactionTypes["Payment"])
		require.Equal(t, int32(0), defs.TransactionResults["tesSUCCESS"])
		require.Equal(t, "Payment", defs.transactionTypeNamesByCode[0])
		require.Equal(t, "AccountRoot", defs.ledgerEntryTypeNamesByCode[97])

		txName, err := defs.GetTransactionTypeNameByTransactionTypeCode(0)
		require.NoError(t, err)
		require.Equal(t, "Payment", txName)

		leName, err := defs.GetLedgerEntryTypeNameByLedgerEntryTypeCode(97)
		require.NoError(t, err)
		require.Equal(t, "AccountRoot", leName)
	})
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
