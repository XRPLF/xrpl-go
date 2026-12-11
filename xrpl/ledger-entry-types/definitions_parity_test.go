package ledger

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/xrpl/queries/server"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	soeRequired = 0
	soeOptional = 1
	soeDefault  = 2
)

type jsonStructField struct {
	omitEmpty bool
	omitZero  bool
	typ       reflect.Type
}

// commonJSONNames maps common LEDGER_ENTRY_FORMATS field names whose JSON-RPC
// key differs from the binary-codec field name.
var commonJSONNames = map[string]string{
	"LedgerIndex": "index",
}

// sponsorableLedgerEntries lists the implemented entries that expose the common
// Sponsor field. Matches xrpld 3.5.0 isLedgerEntrySupportedBySponsorship
// (SponsorHelpers.cpp) plus AccountRoot, minus RippleState (which uses
// LowSponsor/HighSponsor) and unimplemented TransactionProposal.
var sponsorableLedgerEntries = map[string]bool{
	"AccountRoot":     true,
	"Check":           true,
	"Credential":      true,
	"Delegate":        true,
	"DepositPreauth":  true,
	"Escrow":          true,
	"MPToken":         true,
	"MPTokenIssuance": true,
	"PayChannel":      true,
	"SignerList":      true,
}

// unimplementedLedgerEntries lists LEDGER_ENTRY_FORMATS entries from deferred
// xrpld 3.5.0 amendments outside the XLS-99 and LoanBroker.DomainID scope.
var unimplementedLedgerEntries = map[string]string{
	"TransactionProposal": "deferred amendment featureCosign (xrpld 3.5.0)",
}

// unimplementedLedgerFields lists "Entry.Field" specs from deferred xrpld 3.5.0
// amendments outside the XLS-99 and LoanBroker.DomainID scope.
var unimplementedLedgerFields = map[string]string{
	"Escrow.Bytecode":               "deferred amendment featureSmartEscrow (xrpld 3.5.0)",
	"Escrow.Data":                   "deferred amendment featureSmartEscrow (xrpld 3.5.0)",
	"FeeSettings.BytecodeSizeLimit": "deferred amendment featureSmartEscrow (xrpld 3.5.0)",
	"FeeSettings.GasLimit":          "deferred amendment featureSmartEscrow (xrpld 3.5.0)",
	"FeeSettings.GasPrice":          "deferred amendment featureSmartEscrow (xrpld 3.5.0)",
	"Vault.AssetsDeployed":          "deferred Vault accounting fields in featureLendingProtocolV1_2 (xrpld 3.5.0)",
	"Vault.YieldUnrealized":         "deferred Vault accounting fields in featureLendingProtocolV1_2 (xrpld 3.5.0)",
}

// soeOptionalValueScalars lists "Entry.Field" specs that are soeOPTIONAL in
// xrpld yet modeled as non-pointer scalar values with omitempty in xrpl-go.
// Reasons distinguish protocol never-zero invariants from pre-existing legacy
// API fields. Scalar widths are enforced separately by assertWireTypeCompatible.
var soeOptionalValueScalars = map[string]string{
	"AMM.PreviousTxnLgrSeq":            "protocol never zero: ledger sequence >= 1",
	"AccountRoot.FirstNFTokenSequence": "protocol never zero: account sequence >= 1",
	"AccountRoot.TickSize":             "protocol never zero: valid tick sizes are 3..15",
	"AccountRoot.TicketCount":          "protocol never zero: omitted when 0 (1..250)",
	"AccountRoot.TransferRate":         "protocol never zero: valid rates are 1e9..2e9",
	"AccountRoot.WalletSize":           "legacy: unused field, never set on ledger",
	"Amendments.PreviousTxnLgrSeq":     "protocol never zero: ledger sequence >= 1",
	"Check.DestinationTag":             "legacy API: non-pointer uint32 (explicit 0 is lost on omitempty)",
	"Check.Expiration":                 "protocol never zero: CheckCreate preflight rejects 0",
	"Check.SourceTag":                  "legacy API: non-pointer uint32 (explicit 0 is lost on omitempty)",
	"Credential.Expiration":            "protocol never zero: CredentialCreate doApply rejects past/zero expirations (tecEXPIRED)",
	"DirectoryNode.PreviousTxnLgrSeq":  "protocol never zero: ledger sequence >= 1",
	"Escrow.CancelAfter":               "legacy API: non-pointer uint32",
	"Escrow.DestinationTag":            "legacy API: non-pointer uint32 (explicit 0 is lost on omitempty)",
	"Escrow.FinishAfter":               "legacy API: non-pointer uint32",
	"Escrow.Sequence":                  "protocol never zero: transaction sequence >= 1",
	"Escrow.SourceTag":                 "legacy API: non-pointer uint32 (explicit 0 is lost on omitempty)",
	"Escrow.TransferRate":              "protocol never zero: copied from issuer rate (1e9..2e9)",
	"FeeSettings.PreviousTxnLgrSeq":    "protocol never zero: ledger sequence >= 1",
	"LedgerHashes.FirstLedgerSequence": "protocol never zero: ledger sequence >= 1",
	"LedgerHashes.LastLedgerSequence":  "protocol never zero: ledger sequence >= 1",
	"MPToken.AuditorKeyMirrorEpoch":    "protocol never zero: XLS-99 omits epoch 0; stored values >= 1",
	"MPToken.IssuerKeyMirrorEpoch":     "protocol never zero: XLS-99 omits epoch 0; stored values >= 1",
	"MPTokenIssuance.AuditorKeyEpoch":  "protocol never zero: XLS-99 omits epoch 0; stored values >= 1",
	"MPTokenIssuance.IssuerKeyEpoch":   "protocol never zero: XLS-99 omits epoch 0; stored values >= 1",
	"NFTokenOffer.Expiration":          "protocol never zero: NFTokenCreateOffer preflight rejects 0",
	"NegativeUNL.PreviousTxnLgrSeq":    "protocol never zero: ledger sequence >= 1",
	"Offer.Expiration":                 "protocol never zero: OfferCreate preflight rejects 0",
	"PayChannel.CancelAfter":           "legacy API: non-pointer uint32",
	"PayChannel.DestinationTag":        "legacy API: non-pointer uint32 (explicit 0 is lost on omitempty)",
	"PayChannel.Expiration":            "legacy API: non-pointer uint32",
	"PayChannel.Sequence":              "protocol never zero: transaction sequence >= 1",
	"PayChannel.SourceTag":             "legacy API: non-pointer uint32 (explicit 0 is lost on omitempty)",
	"RippleState.HighQualityIn":        "protocol never zero: 0 represents face value and is omitted",
	"RippleState.HighQualityOut":       "protocol never zero: 0 represents face value and is omitted",
	"RippleState.LowQualityIn":         "protocol never zero: 0 represents face value and is omitted",
	"RippleState.LowQualityOut":        "protocol never zero: 0 represents face value and is omitted",
}

func loadDefinitionsSnapshot(t *testing.T) (map[string][]server.DefinitionFormatField, []server.DefinitionFormatField) {
	t.Helper()
	defsPath := filepath.Join("..", "..", "binary-codec", "definitions", "definitions.json")
	raw, err := os.ReadFile(defsPath)
	require.NoError(t, err)

	var defs server.DefinitionsResponse
	require.NoError(t, json.Unmarshal(raw, &defs))
	require.NoError(t, defs.Validate())
	require.NotEmpty(t, defs.LedgerEntryFormats)

	formats := maps.Clone(defs.LedgerEntryFormats)
	commonSpecs := formats["common"]
	require.NotEmpty(t, commonSpecs)
	delete(formats, "common")

	expectedTypes := make([]string, 0, len(defs.LedgerEntryTypes))
	for entryType, code := range defs.LedgerEntryTypes {
		if code < 0 {
			continue // skip Invalid (-1)
		}
		expectedTypes = append(expectedTypes, entryType)
	}
	slices.Sort(expectedTypes)
	require.Equal(t, expectedTypes, slices.Sorted(maps.Keys(formats)),
		"LEDGER_ENTRY_TYPES (code >= 0) and LEDGER_ENTRY_FORMATS (excluding common) must match")

	return formats, commonSpecs
}

func expectedEntrySpecs(entryName string, commonSpecs, entrySpecs []server.DefinitionFormatField) []server.DefinitionFormatField {
	specs := make([]server.DefinitionFormatField, 0, len(commonSpecs)+len(entrySpecs))
	for _, spec := range commonSpecs {
		if spec.Name == "Sponsor" && !sponsorableLedgerEntries[entryName] {
			continue
		}
		specs = append(specs, spec)
	}
	return append(specs, entrySpecs...)
}

func TestLedgerEntryDefinitionsParity(t *testing.T) {
	formats, commonSpecs := loadDefinitionsSnapshot(t)
	codecDefs := definitions.Get()

	for _, entryName := range slices.Sorted(maps.Keys(formats)) {
		entrySpecs := formats[entryName]
		t.Run(entryName, func(t *testing.T) {
			t.Parallel()

			obj, err := EmptyLedgerObject(entryName)
			if _, deferred := unimplementedLedgerEntries[entryName]; deferred {
				require.Error(t, err, "entry %q is implemented; remove it from unimplementedLedgerEntries", entryName)
				return
			}
			require.NoError(t, err, "ledger entry %q in definitions.json is not registered in EmptyLedgerObject", entryName)
			require.Equal(t, EntryType(entryName), obj.EntryType())

			structType := reflect.TypeOf(obj).Elem()
			fields := structJSONFields(t, structType)

			for _, spec := range expectedEntrySpecs(entryName, commonSpecs, entrySpecs) {
				jsonName := spec.Name
				if renamed, ok := commonJSONNames[spec.Name]; ok {
					jsonName = renamed
				}
				key := entryName + "." + spec.Name
				sf, exists := fields[jsonName]
				delete(fields, jsonName)

				if _, deferred := unimplementedLedgerFields[key]; deferred {
					assert.False(t, exists, "%s is now implemented; remove it from unimplementedLedgerFields", key)
					continue
				}
				if !assert.True(t, exists, "%s (optionality=%d) is missing on struct %s", key, spec.Optionality, structType.Name()) {
					continue
				}

				omits, deadOmitEmpty := fieldOmitsZero(sf)
				assert.False(t, deadOmitEmpty, "%s uses json:\",omitempty\" on non-pointer struct %s; use omitzero", key, sf.typ)
				switch spec.Optionality {
				case soeRequired:
					assert.False(t, omits, "%s is soeREQUIRED and must not omit empty/zero", key)
				case soeOptional, soeDefault:
					assert.True(t, omits, "%s (optionality=%d) must omit empty/zero", key, spec.Optionality)
				default:
					t.Errorf("unexpected optionality %d for %s", spec.Optionality, key)
				}

				wireType, err := codecDefs.GetTypeNameByFieldName(spec.Name)
				if assert.NoError(t, err, "definitions.Get() missing field %q for %s", spec.Name, key) {
					assertWireTypeCompatible(t, key, spec.Name, wireType, sf.typ)
				}

				reason, waived := soeOptionalValueScalars[key]
				needsWaiver := spec.Optionality == soeOptional && isZeroOmittedScalar(sf.typ)
				assert.Equal(t, needsWaiver, waived, "%s: soeOPTIONAL scalar %s must use *T or have a matching soeOptionalValueScalars entry (waiver=%q)", key, sf.typ, reason)
			}

			assert.Empty(t, slices.Sorted(maps.Keys(fields)), "%s has JSON fields not in LEDGER_ENTRY_FORMATS[%q]", structType.Name(), entryName)
		})
	}
}

func TestLedgerEntryParityAllowlists(t *testing.T) {
	formats, commonSpecs := loadDefinitionsSnapshot(t)

	known := make(map[string]bool)
	for entryName, entrySpecs := range formats {
		known[entryName] = true
		for _, spec := range slices.Concat(commonSpecs, entrySpecs) {
			known[entryName+"."+spec.Name] = true
		}
	}

	for _, keys := range []func(func(string) bool){
		maps.Keys(unimplementedLedgerEntries),
		maps.Keys(sponsorableLedgerEntries),
		maps.Keys(unimplementedLedgerFields),
		maps.Keys(soeOptionalValueScalars),
	} {
		for key := range keys {
			assert.True(t, known[key], "stale parity allowlist entry %s: not in LEDGER_ENTRY_FORMATS", key)
		}
	}
}

func structJSONFields(t *testing.T, structType reflect.Type) map[string]jsonStructField {
	t.Helper()
	fields := make(map[string]jsonStructField, structType.NumField())
	for f := range structType.Fields() {
		require.False(t, f.Anonymous, "embedded struct %s on %s is not supported by parity reflection", f.Name, structType.Name())
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if name == "" {
			name = f.Name
		}
		var omitEmpty, omitZero bool
		for opt := range strings.SplitSeq(opts, ",") {
			switch opt {
			case "omitempty":
				omitEmpty = true
			case "omitzero":
				omitZero = true
			}
		}
		require.NotContains(t, fields, name, "duplicate JSON field %q on %s", name, structType.Name())
		fields[name] = jsonStructField{
			omitEmpty: omitEmpty,
			omitZero:  omitZero,
			typ:       f.Type,
		}
	}
	return fields
}

func fieldOmitsZero(sf jsonStructField) (omits, deadOmitEmpty bool) {
	if sf.typ.Kind() == reflect.Struct {
		return sf.omitZero, sf.omitEmpty && !sf.omitZero
	}
	return sf.omitEmpty || sf.omitZero, false
}

// assertWireTypeCompatible verifies outer Go type compatibility against xrpld's
// FIELDS wire type. STObject and STArray check outer JSON container shape only;
// nested object and element layouts are verified by per-entry wire tests.
func assertWireTypeCompatible(t *testing.T, key, fieldName, wireType string, goType reflect.Type) {
	t.Helper()
	if fieldName == "LedgerEntryType" {
		assert.Equal(t, "UInt16", wireType, "%s must have wire type UInt16", key)
		assert.Equal(t, reflect.TypeFor[EntryType](), goType, "%s must have type EntryType", key)
		return
	}

	base := goType
	if base.Kind() == reflect.Pointer {
		base = base.Elem()
	}

	var ok bool
	switch wireType {
	case "UInt8":
		ok = base.Kind() == reflect.Uint8
	case "UInt16":
		ok = base.Kind() == reflect.Uint16
	case "UInt32":
		ok = base.Kind() == reflect.Uint32
	case "Int32":
		ok = base.Kind() == reflect.Int32
	case "UInt64", "Hash128", "Hash160", "Hash192", "Hash256", "Blob", "Number", "AccountID":
		ok = base.Kind() == reflect.String
	case "Vector256":
		ok = goType == reflect.TypeFor[[]types.Hash256]()
	case "STArray":
		ok = goType.Kind() == reflect.Slice
	case "Issue":
		ok = base == reflect.TypeFor[Asset]()
	case "XChainBridge":
		ok = base == reflect.TypeFor[types.XChainBridge]()
	case "STObject":
		ok = base.Kind() == reflect.Struct
	case "Amount":
		ok = goType == reflect.TypeFor[types.CurrencyAmount]() ||
			base == reflect.TypeFor[types.XRPCurrencyAmount]() ||
			base == reflect.TypeFor[types.IssuedCurrencyAmount]() ||
			base == reflect.TypeFor[types.MPTCurrencyAmount]()
	default:
		t.Errorf("unhandled XRPL wire type %q for %s (Go type %s)", wireType, key, goType)
		return
	}
	assert.True(t, ok, "%s has Go type %s, incompatible with XRPL wire type %s", key, goType, wireType)
}

func isZeroOmittedScalar(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}
