package ledger

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type jsonStructField struct {
	omitEmpty bool
	omitZero  bool
	typ       reflect.Type
}

type parityExceptionKind uint8

const (
	deferredEntry parityExceptionKind = iota + 1
	deferredField
	neverZeroScalar
	knownDivergence
)

type parityException struct {
	kind   parityExceptionKind
	reason string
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

// parityExceptions lists intentional and tracked exceptions to strict xrpld
// LEDGER_ENTRY_FORMATS parity. Scalar widths are still enforced separately by
// assertWireTypeCompatible.
var parityExceptions = map[string]parityException{
	// Deferred xrpld 3.5.0 ledger entries outside the XLS-99 and LoanBroker.DomainID scope.
	"TransactionProposal": {kind: deferredEntry, reason: "deferred amendment featureCosign (xrpld 3.5.0)"},

	// Deferred xrpld 3.5.0 ledger fields outside the XLS-99 and LoanBroker.DomainID scope.
	"Escrow.Bytecode":               {kind: deferredField, reason: "deferred amendment featureSmartEscrow (xrpld 3.5.0)"},
	"Escrow.Data":                   {kind: deferredField, reason: "deferred amendment featureSmartEscrow (xrpld 3.5.0)"},
	"FeeSettings.BytecodeSizeLimit": {kind: deferredField, reason: "deferred amendment featureSmartEscrow (xrpld 3.5.0)"},
	"FeeSettings.GasLimit":          {kind: deferredField, reason: "deferred amendment featureSmartEscrow (xrpld 3.5.0)"},
	"FeeSettings.GasPrice":          {kind: deferredField, reason: "deferred amendment featureSmartEscrow (xrpld 3.5.0)"},
	"Vault.AssetsDeployed":          {kind: deferredField, reason: "deferred Vault accounting fields in featureLendingProtocolV1_2 (xrpld 3.5.0)"},
	"Vault.YieldUnrealized":         {kind: deferredField, reason: "deferred Vault accounting fields in featureLendingProtocolV1_2 (xrpld 3.5.0)"},

	// Intentional non-pointer scalars for soeOPTIONAL fields that xrpld never stores as 0
	// (enforced by preflight or protocol invariants).
	"AMM.PreviousTxnLgrSeq":            {kind: neverZeroScalar, reason: "ledger sequence >= 1"},
	"AccountRoot.FirstNFTokenSequence": {kind: neverZeroScalar, reason: "account sequence >= 1"},
	"AccountRoot.TickSize":             {kind: neverZeroScalar, reason: "valid tick sizes are 3..15"},
	"AccountRoot.TicketCount":          {kind: neverZeroScalar, reason: "omitted when 0 (1..250)"},
	"AccountRoot.TransferRate":         {kind: neverZeroScalar, reason: "valid rates are 1e9..2e9"},
	"AccountRoot.WalletSize":           {kind: neverZeroScalar, reason: "unused legacy field, never set on ledger"},
	"Amendments.PreviousTxnLgrSeq":     {kind: neverZeroScalar, reason: "ledger sequence >= 1"},
	"Check.Expiration":                 {kind: neverZeroScalar, reason: "CheckCreate preflight rejects 0"},
	"DirectoryNode.PreviousTxnLgrSeq":  {kind: neverZeroScalar, reason: "ledger sequence >= 1"},
	"Escrow.Sequence":                  {kind: neverZeroScalar, reason: "transaction sequence >= 1"},
	"Escrow.TransferRate":              {kind: neverZeroScalar, reason: "copied from issuer rate (1e9..2e9)"},
	"FeeSettings.PreviousTxnLgrSeq":    {kind: neverZeroScalar, reason: "ledger sequence >= 1"},
	"LedgerHashes.FirstLedgerSequence": {kind: neverZeroScalar, reason: "ledger sequence >= 1"},
	"LedgerHashes.LastLedgerSequence":  {kind: neverZeroScalar, reason: "ledger sequence >= 1"},
	"MPToken.AuditorKeyMirrorEpoch":    {kind: neverZeroScalar, reason: "XLS-99 omits epoch 0; stored values >= 1"},
	"MPToken.IssuerKeyMirrorEpoch":     {kind: neverZeroScalar, reason: "XLS-99 omits epoch 0; stored values >= 1"},
	"MPTokenIssuance.AuditorKeyEpoch":  {kind: neverZeroScalar, reason: "XLS-99 omits epoch 0; stored values >= 1"},
	"MPTokenIssuance.IssuerKeyEpoch":   {kind: neverZeroScalar, reason: "XLS-99 omits epoch 0; stored values >= 1"},
	"NFTokenOffer.Expiration":          {kind: neverZeroScalar, reason: "NFTokenCreateOffer preflight rejects 0"},
	"NegativeUNL.PreviousTxnLgrSeq":    {kind: neverZeroScalar, reason: "ledger sequence >= 1"},
	"Offer.Expiration":                 {kind: neverZeroScalar, reason: "OfferCreate preflight rejects 0"},
	"PayChannel.Sequence":              {kind: neverZeroScalar, reason: "transaction sequence >= 1"},
	"RippleState.HighQualityIn":        {kind: neverZeroScalar, reason: "0 represents face value and is omitted"},
	"RippleState.HighQualityOut":       {kind: neverZeroScalar, reason: "0 represents face value and is omitted"},
	"RippleState.LowQualityIn":         {kind: neverZeroScalar, reason: "0 represents face value and is omitted"},
	"RippleState.LowQualityOut":        {kind: neverZeroScalar, reason: "0 represents face value and is omitted"},

	// Tracked legacy API divergences where non-pointer uint32 with omitempty drops explicit 0.
	"Check.DestinationTag":      {kind: knownDivergence, reason: "legacy non-pointer uint32: explicit 0 is lost on omitempty"},
	"Check.SourceTag":           {kind: knownDivergence, reason: "legacy non-pointer uint32: explicit 0 is lost on omitempty"},
	"Credential.Expiration":     {kind: knownDivergence, reason: "legacy non-pointer uint32 (doApply rejects past/zero via closeTime, not preflight)"},
	"Escrow.CancelAfter":        {kind: knownDivergence, reason: "legacy non-pointer uint32 (doApply rejects past/zero via closeTime, not preflight)"},
	"Escrow.DestinationTag":     {kind: knownDivergence, reason: "legacy non-pointer uint32: explicit 0 is lost on omitempty"},
	"Escrow.FinishAfter":        {kind: knownDivergence, reason: "legacy non-pointer uint32 (doApply rejects past/zero via closeTime, not preflight)"},
	"Escrow.SourceTag":          {kind: knownDivergence, reason: "legacy non-pointer uint32: explicit 0 is lost on omitempty"},
	"PayChannel.CancelAfter":    {kind: knownDivergence, reason: "legacy non-pointer uint32"},
	"PayChannel.DestinationTag": {kind: knownDivergence, reason: "legacy non-pointer uint32: explicit 0 is lost on omitempty"},
	"PayChannel.Expiration":     {kind: knownDivergence, reason: "legacy non-pointer uint32"},
	"PayChannel.SourceTag":      {kind: knownDivergence, reason: "legacy non-pointer uint32: explicit 0 is lost on omitempty"},
}

func loadLedgerEntryFormats(t *testing.T, defs *definitions.Definitions) (map[string][]definitions.FormatField, []definitions.FormatField) {
	t.Helper()
	require.NotEmpty(t, defs.LedgerEntryFormats)

	formats := maps.Clone(defs.LedgerEntryFormats)
	commonSpecs := formats["common"]
	require.NotEmpty(t, commonSpecs)
	delete(formats, "common")

	for _, spec := range commonSpecs {
		require.NotEmpty(t, spec.Name, "common format field must have a name")
		require.GreaterOrEqual(t, spec.Optionality, definitions.SOERequired,
			"common.%s has out-of-range optionality %d", spec.Name, spec.Optionality)
		require.LessOrEqual(t, spec.Optionality, definitions.SOEDefault,
			"common.%s has out-of-range optionality %d", spec.Name, spec.Optionality)
	}
	for _, entryName := range slices.Sorted(maps.Keys(formats)) {
		specs := formats[entryName]
		require.NotEmpty(t, entryName)
		require.NotEmpty(t, specs, "%s has no format fields", entryName)
		for _, spec := range specs {
			require.NotEmpty(t, spec.Name, "%s format field must have a name", entryName)
			require.GreaterOrEqual(t, spec.Optionality, definitions.SOERequired,
				"%s.%s has out-of-range optionality %d", entryName, spec.Name, spec.Optionality)
			require.LessOrEqual(t, spec.Optionality, definitions.SOEDefault,
				"%s.%s has out-of-range optionality %d", entryName, spec.Name, spec.Optionality)
		}
	}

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

func expectedEntrySpecs(entryName string, commonSpecs, entrySpecs []definitions.FormatField) []definitions.FormatField {
	specs := make([]definitions.FormatField, 0, len(commonSpecs)+len(entrySpecs))
	for _, spec := range commonSpecs {
		if spec.Name == "Sponsor" && !sponsorableLedgerEntries[entryName] {
			continue
		}
		specs = append(specs, spec)
	}
	return append(specs, entrySpecs...)
}

func TestLedgerEntryDefinitionsParity(t *testing.T) {
	t.Parallel()

	codecDefs := definitions.Get()
	formats, commonSpecs := loadLedgerEntryFormats(t, codecDefs)

	for _, entryName := range slices.Sorted(maps.Keys(formats)) {
		entrySpecs := formats[entryName]
		t.Run(entryName, func(t *testing.T) {
			t.Parallel()

			obj, err := EmptyLedgerObject(entryName)
			if exc, ok := parityExceptions[entryName]; ok && exc.kind == deferredEntry {
				var unrecognized ErrUnrecognizedLedgerObjectType
				require.ErrorAs(t, err, &unrecognized, "entry %q is implemented; remove it from parityExceptions", entryName)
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

				exc, hasExc := parityExceptions[key]
				if hasExc && exc.kind == deferredField {
					assert.False(t, exists, "%s is now implemented; remove it from parityExceptions", key)
					continue
				}
				if !assert.True(t, exists, "%s (optionality=%d) is missing on struct %s", key, spec.Optionality, structType.Name()) {
					continue
				}

				omits, deadOmitEmpty := fieldOmitsZero(sf)
				assert.False(t, deadOmitEmpty, "%s uses json:\",omitempty\" on non-pointer struct %s; use omitzero", key, sf.typ)
				switch spec.Optionality {
				case definitions.SOERequired:
					assert.False(t, omits, "%s is soeREQUIRED and must not omit empty/zero", key)
				case definitions.SOEOptional, definitions.SOEDefault:
					assert.True(t, omits, "%s (optionality=%d) must omit empty/zero", key, spec.Optionality)
				default:
					t.Errorf("unexpected optionality %d for %s", spec.Optionality, key)
				}

				wireType, typeErr := codecDefs.GetTypeNameByFieldName(spec.Name)
				if assert.NoError(t, typeErr, "definitions.Get() missing field %q for %s", spec.Name, key) {
					assertWireTypeCompatible(t, key, spec.Name, wireType, sf.typ)
				}

				waived := hasExc && (exc.kind == neverZeroScalar || exc.kind == knownDivergence)
				needsWaiver := spec.Optionality == definitions.SOEOptional && isZeroOmittedScalar(sf.typ)
				assert.Equal(t, needsWaiver, waived, "%s: soeOPTIONAL scalar %s must use *T or have a matching parityExceptions entry (reason=%q)", key, sf.typ, exc.reason)
			}

			assert.Empty(t, slices.Sorted(maps.Keys(fields)), "%s has JSON fields not in LEDGER_ENTRY_FORMATS[%q]", structType.Name(), entryName)
		})
	}
}

func TestLedgerEntryParityAllowlists(t *testing.T) {
	t.Parallel()

	formats, commonSpecs := loadLedgerEntryFormats(t, definitions.Get())

	knownEntries := make(map[string]bool, len(formats))
	knownFields := make(map[string]bool)
	for entryName, entrySpecs := range formats {
		knownEntries[entryName] = true
		if exc, ok := parityExceptions[entryName]; ok && exc.kind == deferredEntry {
			continue
		}
		for _, spec := range expectedEntrySpecs(entryName, commonSpecs, entrySpecs) {
			knownFields[entryName+"."+spec.Name] = true
		}
	}

	for _, key := range slices.Sorted(maps.Keys(parityExceptions)) {
		exc := parityExceptions[key]
		assert.NotEmpty(t, exc.reason, "parityExceptions[%q] must document a reason", key)
		switch exc.kind {
		case deferredEntry:
			assert.True(t, knownEntries[key], "stale parityExceptions entry %s: not in LEDGER_ENTRY_FORMATS", key)
		case deferredField, neverZeroScalar, knownDivergence:
			assert.True(t, knownFields[key], "stale parityExceptions field %s: not an active expected ledger entry field", key)
		default:
			t.Errorf("unknown parityExceptionKind %d for %s", exc.kind, key)
		}
	}

	for _, entryName := range slices.Sorted(maps.Keys(sponsorableLedgerEntries)) {
		assert.True(t, knownEntries[entryName], "stale sponsorableLedgerEntries entry %s: not in LEDGER_ENTRY_FORMATS", entryName)
		assert.NotEqual(t, deferredEntry, parityExceptions[entryName].kind, "deferred entry %s must not be in sponsorableLedgerEntries", entryName)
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

func TestLedgerEntryFlagsParity(t *testing.T) {
	ledgerEntryFlags := definitions.Get().LedgerEntryFlags
	require.NotEmpty(t, ledgerEntryFlags)

	tests := []struct {
		entryType string
		parse     func(uint32) any
	}{
		{entryType: "AccountRoot", parse: func(f uint32) any { return ParseAccountRootFlags(f) }},
		{entryType: "MPTokenIssuance", parse: func(f uint32) any { return ParseMPTokenIssuanceFlags(f) }},
	}

	for _, tt := range tests {
		t.Run(tt.entryType, func(t *testing.T) {
			expectedFlags, ok := ledgerEntryFlags[tt.entryType]
			require.True(t, ok, "missing LEDGER_ENTRY_FLAGS[%q] in definitions", tt.entryType)

			zeroVal := reflect.ValueOf(tt.parse(0))
			typ := zeroVal.Type()
			structFields := make(map[string]int, typ.NumField())
			for i := range typ.NumField() {
				tagName, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
				structFields[tagName] = i
			}

			require.Equal(t, slices.Sorted(maps.Keys(expectedFlags)), slices.Sorted(maps.Keys(structFields)))

			for flagName, bit := range expectedFlags {
				parsed := reflect.ValueOf(tt.parse(bit))
				for name, idx := range structFields {
					assert.Equal(t, name == flagName, parsed.Field(idx).Bool(), "%s bit 0x%x field %s", tt.entryType, bit, name)
				}
			}
		})
	}

	t.Run("ParseLedgerEntryFlags covers all definitions", func(t *testing.T) {
		for defKey, expectedFlags := range ledgerEntryFlags {
			entryType := EntryType(defKey)
			if defKey == "DirNode" {
				entryType = DirectoryNodeEntry
			}
			for flagName, bit := range expectedFlags {
				require.Equal(t, map[string]bool{flagName: true}, ParseLedgerEntryFlags(entryType, bit), "%s bit 0x%x", entryType, bit)
			}
		}
	})
}
