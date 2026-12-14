// Package definitions contains XRPL binary codec field and type definitions.
package definitions

import (
	"bytes"
	_ "embed"
	"fmt"
	"maps"
	"math"

	"github.com/ugorji/go/codec"
)

var (
	//go:embed definitions.json
	docBytes []byte

	// definitions is the singleton instance of the Definitions struct.
	definitions *Definitions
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
type Definitions struct {
	Types                  map[string]int32
	LedgerEntryTypes       map[string]int32
	LedgerEntryFormats     map[string][]FormatField
	Fields                 fieldInstanceMap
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

// DefaultDefinitionsJSON returns a copy of the embedded definitions.json bytes.
func DefaultDefinitionsJSON() []byte {
	return bytes.Clone(docBytes)
}

type definitionsDoc struct {
	Types              map[string]int32         `json:"TYPES"`
	LedgerEntryTypes   map[string]int32         `json:"LEDGER_ENTRY_TYPES"`
	LedgerEntryFormats map[string][]FormatField `json:"LEDGER_ENTRY_FORMATS"`
	Fields             [][]any                  `json:"FIELDS"`
	TransactionResults map[string]int32         `json:"TRANSACTION_RESULTS"`
	TransactionTypes   map[string]int32         `json:"TRANSACTION_TYPES"`
}

// LoadDefinitions parses a JSON definitions document (matching definitions.json or
// the result of a server_definitions RPC call) into a standalone Definitions instance.
// It does not modify the package singleton returned by Get.
func LoadDefinitions(jsonBytes []byte) (*Definitions, error) {
	if len(bytes.TrimSpace(jsonBytes)) == 0 {
		return nil, fmt.Errorf("%w: empty input", ErrInvalidDefinitions)
	}

	var jh codec.JsonHandle
	jh.MapKeyAsString = true
	jh.SignedInteger = true

	dec := codec.NewDecoderBytes(jsonBytes, &jh)
	var data definitionsDoc
	if err := dec.Decode(&data); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidDefinitions, err)
	}
	if len(bytes.TrimSpace(jsonBytes[dec.NumBytesRead():])) != 0 {
		return nil, fmt.Errorf("%w: trailing data after JSON document", ErrInvalidDefinitions)
	}

	if len(data.Types) == 0 {
		return nil, fmt.Errorf("%w: missing TYPES", ErrInvalidDefinitions)
	}
	if len(data.LedgerEntryTypes) == 0 {
		return nil, fmt.Errorf("%w: missing LEDGER_ENTRY_TYPES", ErrInvalidDefinitions)
	}
	if len(data.Fields) == 0 {
		return nil, fmt.Errorf("%w: missing FIELDS", ErrInvalidDefinitions)
	}
	if len(data.TransactionResults) == 0 {
		return nil, fmt.Errorf("%w: missing TRANSACTION_RESULTS", ErrInvalidDefinitions)
	}
	if len(data.TransactionTypes) == 0 {
		return nil, fmt.Errorf("%w: missing TRANSACTION_TYPES", ErrInvalidDefinitions)
	}

	if err := validateEnumMap("TYPES", data.Types, isValidTypeCode); err != nil {
		return nil, err
	}
	if err := validateEnumMap("LEDGER_ENTRY_TYPES", data.LedgerEntryTypes, isValidUInt16EnumCode); err != nil {
		return nil, err
	}
	if err := validateEnumMap("TRANSACTION_RESULTS", data.TransactionResults, isValidTransactionResultCode); err != nil {
		return nil, err
	}
	if err := validateEnumMap("TRANSACTION_TYPES", data.TransactionTypes, isValidUInt16EnumCode); err != nil {
		return nil, err
	}

	fields, err := convertToFieldInstanceMap(data.Fields)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidDefinitions, err)
	}

	d := &Definitions{
		Types:              data.Types,
		Fields:             fields,
		LedgerEntryTypes:   data.LedgerEntryTypes,
		LedgerEntryFormats: data.LedgerEntryFormats,
		TransactionResults: data.TransactionResults,
		TransactionTypes:   data.TransactionTypes,
	}

	if err := d.addFieldHeadersAndOrdinals(); err != nil {
		return nil, err
	}
	if err := d.createFieldIDNameMap(); err != nil {
		return nil, err
	}
	d.initializePermissions()

	return d, nil
}

func validateEnumMap(section string, m map[string]int32, validCode func(name string, code int32) bool) error {
	seen := make(map[int32]string, len(m))
	for name, code := range m {
		if name == "" {
			return fmt.Errorf("%w: %s: empty enum name", ErrInvalidDefinitions, section)
		}
		if !validCode(name, code) {
			return fmt.Errorf("%w: %s[%q]: code %d out of range", ErrInvalidDefinitions, section, name, code)
		}
		if prev, exists := seen[code]; exists {
			return fmt.Errorf("%w: %s: duplicate code %d for %q and %q", ErrInvalidDefinitions, section, code, prev, name)
		}
		seen[code] = name
	}
	return nil
}

const minHighLevelTypeCode int32 = 10000

func isValidTypeCode(name string, code int32) bool {
	if (code >= 1 && code <= math.MaxUint8) || (code >= minHighLevelTypeCode && code <= math.MaxInt16) {
		return true
	}
	switch name {
	case "NotPresent":
		return code == 0
	case "Done":
		return code == -1
	case "Unknown":
		return code == -2
	default:
		return false
	}
}

func isValidUInt16EnumCode(name string, code int32) bool {
	if code >= 0 && code <= math.MaxUint16 {
		return true
	}
	return name == "Invalid" && code == -1
}

func isValidTransactionResultCode(_ string, code int32) bool {
	return code >= -399 && code <= math.MaxUint8
}

// Loads JSON from the embedded definitions file into the package singleton.
// The definitions file contains information required for the XRP Ledger's
// canonical binary serialization format:
// `Serialization <https://xrpl.org/serialization.html>`_
func loadDefinitions() {
	d, err := LoadDefinitions(docBytes)
	if err != nil {
		panic(err)
	}
	definitions = d
}

func convertToFieldInstanceMap(m [][]any) (map[string]*FieldInstance, error) {
	nm := make(map[string]*FieldInstance, len(m))

	for i, j := range m {
		if len(j) != 2 {
			return nil, fmt.Errorf("%w: field entry %d must have 2 elements, got %d", ErrUnableToCastFieldInfo, i, len(j))
		}
		k, ok := j[0].(string)
		if !ok || k == "" {
			return nil, fmt.Errorf("%w: field entry %d name must be a non-empty string", ErrUnableToCastFieldInfo, i)
		}
		if _, exists := nm[k]; exists {
			return nil, fmt.Errorf("%w: duplicate field name %q", ErrUnableToCastFieldInfo, k)
		}
		fi, err := castFieldInfo(j[1])
		if err != nil {
			return nil, fmt.Errorf("field %q: %w", k, err)
		}
		nm[k] = &FieldInstance{
			FieldName: k,
			FieldInfo: &fi,
			Ordinal:   fi.Nth,
		}
	}
	return nm, nil
}

func castFieldInfo(v any) (FieldInfo, error) {
	fi, ok := v.(map[string]any)
	if !ok {
		return FieldInfo{}, ErrUnableToCastFieldInfo
	}

	nth, ok := fi["nth"].(int64)
	if !ok || nth < math.MinInt32 || nth > math.MaxInt32 {
		return FieldInfo{}, fmt.Errorf("%w: invalid nth", ErrUnableToCastFieldInfo)
	}
	isVLEncoded, ok := fi["isVLEncoded"].(bool)
	if !ok {
		return FieldInfo{}, fmt.Errorf("%w: invalid isVLEncoded", ErrUnableToCastFieldInfo)
	}
	isSerialized, ok := fi["isSerialized"].(bool)
	if !ok {
		return FieldInfo{}, fmt.Errorf("%w: invalid isSerialized", ErrUnableToCastFieldInfo)
	}
	isSigningField, ok := fi["isSigningField"].(bool)
	if !ok {
		return FieldInfo{}, fmt.Errorf("%w: invalid isSigningField", ErrUnableToCastFieldInfo)
	}
	fieldType, ok := fi["type"].(string)
	if !ok || fieldType == "" {
		return FieldInfo{}, fmt.Errorf("%w: invalid type", ErrUnableToCastFieldInfo)
	}

	return FieldInfo{
		Nth:            int32(nth),
		IsVLEncoded:    isVLEncoded,
		IsSerialized:   isSerialized,
		IsSigningField: isSigningField,
		Type:           fieldType,
	}, nil
}

func (d *Definitions) addFieldHeadersAndOrdinals() error {
	for k, fi := range d.Fields {
		t, err := d.GetTypeCodeByTypeName(fi.Type)
		if err != nil {
			return fmt.Errorf("%w: field %q: %w", ErrInvalidDefinitions, k, err)
		}
		isGenericSentinel := k == "Generic" && fi.Type == "Unknown" && fi.Nth == 0
		if fi.IsSerialized && !isGenericSentinel {
			if t < 1 || t > math.MaxUint8 || fi.Nth < 1 || fi.Nth > math.MaxUint8 {
				return fmt.Errorf("%w: field %q: serialized header (type=%d, nth=%d) out of wire range [1, 255]", ErrInvalidDefinitions, k, t, fi.Nth)
			}
		}

		fi.FieldHeader = &FieldHeader{
			TypeCode:  t,
			FieldCode: fi.Nth,
		}
		fi.Ordinal = (t<<16 | fi.Nth)
	}
	return nil
}

func (d *Definitions) createFieldIDNameMap() error {
	d.FieldIDNameMap = make(map[FieldHeader]string, len(d.Fields))
	for k, fi := range d.Fields {
		if prev, exists := d.FieldIDNameMap[*fi.FieldHeader]; exists {
			return fmt.Errorf("%w: duplicate field header %+v for %q and %q", ErrInvalidDefinitions, *fi.FieldHeader, prev, k)
		}
		d.FieldIDNameMap[*fi.FieldHeader] = k
	}
	return nil
}

// Initializes granular permissions and delegatable permissions mappings for account permission delegation.
func (d *Definitions) initializePermissions() {
	d.GranularPermissions = map[string]int32{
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

	d.DelegatablePermissions = make(map[string]int32, len(d.GranularPermissions)+len(d.TransactionTypes))

	maps.Copy(d.DelegatablePermissions, d.GranularPermissions)

	for txType, value := range d.TransactionTypes {
		d.DelegatablePermissions[txType] = value + 1
	}
}
