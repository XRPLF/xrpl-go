// Package definitions contains XRPL binary codec field and type definitions.
package definitions

import (
	_ "embed"
	"maps"
	"math"

	"github.com/ugorji/go/codec"
)

var (
	//go:embed definitions.json
	docBytes []byte

	// definitions is the singleton instance of the Definitions struct.
	definitions *Definitions

	// Reverse lookup tables for the package singleton's read-only enum maps.
	transactionTypeNamesByCode map[int32]string
	ledgerEntryTypeNamesByCode map[int32]string
)

// FieldOptionality represents xrpld's SOEStyle values for format fields.
type FieldOptionality int32

const (
	// SOEInvalid indicates an invalid format field entry.
	SOEInvalid FieldOptionality = -1
	// SOERequired indicates a field that is always present on the object.
	SOERequired FieldOptionality = 0
	// SOEOptional indicates a field that may be omitted.
	SOEOptional FieldOptionality = 1
	// SOEDefault indicates a field that is omitted when it equals its default value.
	SOEDefault FieldOptionality = 2
)

// FormatField describes a field entry in a ledger entry or transaction format.
type FormatField struct {
	Name        string           `json:"name"`
	Optionality FieldOptionality `json:"optionality"`
}

// Definitions holds the binary serialization definitions for the XRP Ledger, loaded from the RFC JSON document.
// The exported maps are treated as read-only after loadDefinitions populates derived lookup tables.
type Definitions struct {
	Types                  map[string]int32
	LedgerEntryTypes       map[string]int32
	LedgerEntryFormats     map[string][]FormatField
	LedgerEntryFlags       map[string]map[string]uint32
	Fields                 fieldInstanceMap
	TransactionFlags       map[string]map[string]uint32
	TransactionResults     map[string]int32
	TransactionTypes       map[string]int32
	FieldIDNameMap         map[FieldHeader]string
	GranularPermissions    map[string]int32
	DelegatablePermissions map[string]int32
}

// Get returns the singleton instance of Definitions.
func Get() *Definitions {
	return definitions
}

type definitionsDoc struct {
	Types              map[string]int32             `json:"TYPES"`
	LedgerEntryTypes   map[string]int32             `json:"LEDGER_ENTRY_TYPES"`
	LedgerEntryFormats map[string][]FormatField     `json:"LEDGER_ENTRY_FORMATS"`
	LedgerEntryFlags   map[string]map[string]uint32 `json:"LEDGER_ENTRY_FLAGS"`
	Fields             fieldInstanceMap             `json:"FIELDS"`
	TransactionFlags   map[string]map[string]uint32 `json:"TRANSACTION_FLAGS"`
	TransactionResults map[string]int32             `json:"TRANSACTION_RESULTS"`
	TransactionTypes   map[string]int32             `json:"TRANSACTION_TYPES"`
}

// Loads JSON from the definitions file and converts it to a preferred format.
// The definitions file contains information required for the XRP Ledger's
// canonical binary serialization format:
// `Serialization <https://xrpl.org/serialization.html>`_
func loadDefinitions() {
	var jh codec.JsonHandle

	jh.MapKeyAsString = true
	jh.SignedInteger = true

	dec := codec.NewDecoderBytes(docBytes, &jh)
	var data definitionsDoc
	dec.MustDecode(&data)

	definitions = &Definitions{
		Types:              data.Types,
		Fields:             data.Fields,
		LedgerEntryTypes:   data.LedgerEntryTypes,
		LedgerEntryFormats: data.LedgerEntryFormats,
		LedgerEntryFlags:   data.LedgerEntryFlags,
		TransactionFlags:   data.TransactionFlags,
		TransactionResults: data.TransactionResults,
		TransactionTypes:   data.TransactionTypes,
	}

	addFieldHeadersAndOrdinals()
	createFieldIDNameMap()
	createReverseTypeMaps()
	initializePermissions()
}

func isValidUint16Code(code int32) bool {
	return code >= 0 && code <= math.MaxUint16
}

func createReverseTypeMaps() {
	transactionTypeNamesByCode = make(map[int32]string, len(definitions.TransactionTypes))
	for name, code := range definitions.TransactionTypes {
		if isValidUint16Code(code) {
			transactionTypeNamesByCode[code] = name
		}
	}

	ledgerEntryTypeNamesByCode = make(map[int32]string, len(definitions.LedgerEntryTypes))
	for name, code := range definitions.LedgerEntryTypes {
		if isValidUint16Code(code) {
			ledgerEntryTypeNamesByCode[code] = name
		}
	}
}

func convertToFieldInstanceMap(m [][]any) map[string]*FieldInstance {
	nm := make(map[string]*FieldInstance, len(m))

	for _, j := range m {
		k := j[0].(string)
		fi, _ := castFieldInfo(j[1])
		nm[k] = &FieldInstance{
			FieldName: k,
			FieldInfo: &fi,
			Ordinal:   fi.Nth,
		}
	}
	return nm
}

func castFieldInfo(v any) (FieldInfo, error) {
	if fi, ok := v.(map[string]any); ok {
		return FieldInfo{
			// TODO: Check if this is still needed
			//nolint:gosec // G115: integer overflow conversion int64 -> int32, nth is a small field ordinal
			Nth:            int32(fi["nth"].(int64)),
			IsVLEncoded:    fi["isVLEncoded"].(bool),
			IsSerialized:   fi["isSerialized"].(bool),
			IsSigningField: fi["isSigningField"].(bool),
			Type:           fi["type"].(string),
		}, nil
	}
	return FieldInfo{}, ErrUnableToCastFieldInfo
}

func addFieldHeadersAndOrdinals() {
	for k := range definitions.Fields {
		t, _ := definitions.GetTypeCodeByTypeName(definitions.Fields[k].Type)

		if fi, ok := definitions.Fields[k]; ok {
			fi.FieldHeader = &FieldHeader{
				TypeCode:  t,
				FieldCode: definitions.Fields[k].Nth,
			}
			fi.Ordinal = (t<<16 | definitions.Fields[k].Nth)
		}
	}
}

func createFieldIDNameMap() {
	definitions.FieldIDNameMap = make(map[FieldHeader]string, len(definitions.Fields))
	for k := range definitions.Fields {
		fh, _ := definitions.GetFieldHeaderByFieldName(k)

		definitions.FieldIDNameMap[*fh] = k
	}
}

// Initializes granular permissions and delegatable permissions mappings for account permission delegation.
func initializePermissions() {
	definitions.GranularPermissions = map[string]int32{
		"TrustlineAuthorize":     65537,
		"TrustlineFreeze":        65538,
		"TrustlineUnfreeze":      65539,
		"AccountDomainSet":       65540,
		"AccountEmailHashSet":    65541,
		"AccountMessageKeySet":   65542,
		"AccountTransferRateSet": 65543,
		"AccountTickSizeSet":     65544,
		"PaymentMint":            65545,
		"PaymentBurn":            65546,
		"MPTokenIssuanceLock":    65547,
		"MPTokenIssuanceUnlock":  65548,
	}

	definitions.DelegatablePermissions = make(
		map[string]int32,
		len(definitions.GranularPermissions)+len(definitions.TransactionTypes),
	)

	maps.Copy(definitions.DelegatablePermissions, definitions.GranularPermissions)

	for txType, value := range definitions.TransactionTypes {
		if !isValidUint16Code(value) {
			continue
		}
		definitions.DelegatablePermissions[txType] = value + 1
	}
}
