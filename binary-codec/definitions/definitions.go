// Package definitions contains XRPL binary codec field and type definitions.
package definitions

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"strconv"
	"strings"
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
	Fields                 map[string]*FieldInstance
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
	Types              json.RawMessage
	LedgerEntryTypes   json.RawMessage
	LedgerEntryFormats map[string][]FormatField
	Fields             json.RawMessage
	TransactionResults json.RawMessage
	TransactionTypes   json.RawMessage
}

func canonicalSectionKey(key string) (string, bool) {
	for _, section := range [...]string{
		"TYPES",
		"LEDGER_ENTRY_TYPES",
		"LEDGER_ENTRY_FORMATS",
		"FIELDS",
		"TRANSACTION_RESULTS",
		"TRANSACTION_TYPES",
	} {
		if strings.EqualFold(key, section) {
			return section, true
		}
	}
	return "", false
}

func parseDefinitionsDoc(jsonBytes []byte) (definitionsDoc, error) {
	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	tok, err := dec.Token()
	if err != nil {
		return definitionsDoc{}, fmt.Errorf("%w: %w", ErrInvalidDefinitions, err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return definitionsDoc{}, fmt.Errorf("%w: expected JSON object", ErrInvalidDefinitions)
	}

	var data definitionsDoc
	seen := make(map[string]struct{}, 6)
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return definitionsDoc{}, fmt.Errorf("%w: %w", ErrInvalidDefinitions, err)
		}
		key, ok := keyTok.(string)
		if !ok {
			return definitionsDoc{}, fmt.Errorf("%w: expected object key", ErrInvalidDefinitions)
		}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return definitionsDoc{}, fmt.Errorf("%w: %w", ErrInvalidDefinitions, err)
		}

		section, recognized := canonicalSectionKey(key)
		if !recognized {
			continue
		}
		if _, exists := seen[section]; exists {
			return definitionsDoc{}, fmt.Errorf("%w: duplicate section %q", ErrInvalidDefinitions, key)
		}
		seen[section] = struct{}{}

		switch section {
		case "TYPES":
			data.Types = val
		case "LEDGER_ENTRY_TYPES":
			data.LedgerEntryTypes = val
		case "LEDGER_ENTRY_FORMATS":
			formats, err := parseLedgerEntryFormats(val)
			if err != nil {
				return definitionsDoc{}, err
			}
			data.LedgerEntryFormats = formats
		case "FIELDS":
			data.Fields = val
		case "TRANSACTION_RESULTS":
			data.TransactionResults = val
		case "TRANSACTION_TYPES":
			data.TransactionTypes = val
		}
	}

	endTok, err := dec.Token()
	if err != nil {
		return definitionsDoc{}, fmt.Errorf("%w: %w", ErrInvalidDefinitions, err)
	}
	if delim, ok := endTok.(json.Delim); !ok || delim != '}' {
		return definitionsDoc{}, fmt.Errorf("%w: expected closing brace", ErrInvalidDefinitions)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return definitionsDoc{}, fmt.Errorf("%w: trailing data after JSON document", ErrInvalidDefinitions)
	}
	return data, nil
}

func parseLedgerEntryFormats(raw json.RawMessage) (map[string][]FormatField, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: LEDGER_ENTRY_FORMATS: %w", ErrInvalidDefinitions, err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, fmt.Errorf("%w: LEDGER_ENTRY_FORMATS: expected JSON object", ErrInvalidDefinitions)
	}

	out := make(map[string][]FormatField)
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("%w: LEDGER_ENTRY_FORMATS: %w", ErrInvalidDefinitions, err)
		}
		name, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("%w: LEDGER_ENTRY_FORMATS: expected object key", ErrInvalidDefinitions)
		}
		if _, exists := out[name]; exists {
			return nil, fmt.Errorf("%w: LEDGER_ENTRY_FORMATS: duplicate key %q", ErrInvalidDefinitions, name)
		}
		var fields []FormatField
		if err := dec.Decode(&fields); err != nil {
			return nil, fmt.Errorf("%w: LEDGER_ENTRY_FORMATS[%q]: %w", ErrInvalidDefinitions, name, err)
		}
		out[name] = fields
	}

	endTok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: LEDGER_ENTRY_FORMATS: %w", ErrInvalidDefinitions, err)
	}
	if delim, ok := endTok.(json.Delim); !ok || delim != '}' {
		return nil, fmt.Errorf("%w: LEDGER_ENTRY_FORMATS: expected closing brace", ErrInvalidDefinitions)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: LEDGER_ENTRY_FORMATS: trailing data", ErrInvalidDefinitions)
	}
	return out, nil
}

// LoadDefinitions parses a JSON definitions document (matching definitions.json or
// the result of a server_definitions RPC call) into a standalone Definitions instance.
// It does not modify the package singleton returned by Get.
func LoadDefinitions(jsonBytes []byte) (*Definitions, error) {
	if len(bytes.TrimSpace(jsonBytes)) == 0 {
		return nil, fmt.Errorf("%w: empty input", ErrInvalidDefinitions)
	}

	data, err := parseDefinitionsDoc(jsonBytes)
	if err != nil {
		return nil, err
	}

	typesMap, err := parseEnumMap("TYPES", data.Types, isValidTypeCode)
	if err != nil {
		return nil, err
	}
	ledgerEntryTypes, err := parseEnumMap("LEDGER_ENTRY_TYPES", data.LedgerEntryTypes, isValidUInt16EnumCode)
	if err != nil {
		return nil, err
	}
	transactionResults, err := parseEnumMap("TRANSACTION_RESULTS", data.TransactionResults, isValidTransactionResultCode)
	if err != nil {
		return nil, err
	}
	transactionTypes, err := parseEnumMap("TRANSACTION_TYPES", data.TransactionTypes, isValidUInt16EnumCode)
	if err != nil {
		return nil, err
	}

	fields, err := parseFields(data.Fields)
	if err != nil {
		return nil, err
	}

	d := &Definitions{
		Types:              typesMap,
		Fields:             fields,
		LedgerEntryTypes:   ledgerEntryTypes,
		LedgerEntryFormats: data.LedgerEntryFormats,
		TransactionResults: transactionResults,
		TransactionTypes:   transactionTypes,
	}

	if err := d.addFieldHeadersAndOrdinals(); err != nil {
		return nil, err
	}
	if err := d.createFieldIDNameMap(); err != nil {
		return nil, err
	}
	if err := d.validateSpecialFields(); err != nil {
		return nil, err
	}
	if err := d.initializePermissions(); err != nil {
		return nil, err
	}

	return d, nil
}

func parseEnumMap(
	section string,
	raw json.RawMessage,
	validCode func(name string, code int32) bool,
) (map[string]int32, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: missing %s", ErrInvalidDefinitions, section)
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrInvalidDefinitions, section, err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, fmt.Errorf("%w: %s: expected JSON object", ErrInvalidDefinitions, section)
	}

	out := make(map[string]int32)
	seenCodes := make(map[int32]string)
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrInvalidDefinitions, section, err)
		}
		name, ok := keyTok.(string)
		if !ok || name == "" {
			return nil, fmt.Errorf("%w: %s: empty enum name", ErrInvalidDefinitions, section)
		}
		if _, exists := out[name]; exists {
			return nil, fmt.Errorf("%w: %s: duplicate key %q", ErrInvalidDefinitions, section, name)
		}

		valTok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("%w: %s[%q]: %w", ErrInvalidDefinitions, section, name, err)
		}
		num, ok := valTok.(json.Number)
		if !ok {
			return nil, fmt.Errorf("%w: %s[%q]: expected integer code, got %T", ErrInvalidDefinitions, section, name, valTok)
		}
		parsed, err := strconv.ParseInt(num.String(), 10, 32)
		if err != nil {
			return nil, fmt.Errorf("%w: %s[%q]: invalid integer code %q", ErrInvalidDefinitions, section, name, num.String())
		}
		code := int32(parsed)
		if !validCode(name, code) {
			return nil, fmt.Errorf("%w: %s[%q]: code %d out of range", ErrInvalidDefinitions, section, name, code)
		}
		if prev, exists := seenCodes[code]; exists {
			return nil, fmt.Errorf("%w: %s: duplicate code %d for %q and %q", ErrInvalidDefinitions, section, code, prev, name)
		}
		out[name] = code
		seenCodes[code] = name
	}

	endTok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrInvalidDefinitions, section, err)
	}
	if delim, ok := endTok.(json.Delim); !ok || delim != '}' {
		return nil, fmt.Errorf("%w: %s: expected closing brace", ErrInvalidDefinitions, section)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: missing %s", ErrInvalidDefinitions, section)
	}
	return out, nil
}

type rawFieldInfo struct {
	Nth            json.RawMessage
	IsVLEncoded    *bool
	IsSerialized   *bool
	IsSigningField *bool
	Type           *string
}

func canonicalFieldInfoKey(key string) (string, bool) {
	for _, attr := range [...]string{
		"nth",
		"isVLEncoded",
		"isSerialized",
		"isSigningField",
		"type",
	} {
		if strings.EqualFold(key, attr) {
			return attr, true
		}
	}
	return "", false
}

func parseFields(raw json.RawMessage) (map[string]*FieldInstance, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: missing FIELDS", ErrInvalidDefinitions)
	}
	var entries [][]json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("%w: FIELDS: %w", ErrInvalidDefinitions, err)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("%w: missing FIELDS", ErrInvalidDefinitions)
	}

	fields := make(map[string]*FieldInstance, len(entries))
	for i, entry := range entries {
		if len(entry) != 2 {
			return nil, fmt.Errorf("%w: %w: field entry %d must have 2 elements, got %d", ErrInvalidDefinitions, ErrUnableToCastFieldInfo, i, len(entry))
		}
		var name string
		if err := json.Unmarshal(entry[0], &name); err != nil || name == "" {
			return nil, fmt.Errorf("%w: %w: field entry %d name must be a non-empty string", ErrInvalidDefinitions, ErrUnableToCastFieldInfo, i)
		}
		if _, exists := fields[name]; exists {
			return nil, fmt.Errorf("%w: %w: duplicate field name %q", ErrInvalidDefinitions, ErrUnableToCastFieldInfo, name)
		}
		fi, err := parseFieldInfo(entry[1])
		if err != nil {
			return nil, fmt.Errorf("%w: field %q: %w", ErrInvalidDefinitions, name, err)
		}
		fields[name] = &FieldInstance{
			FieldName: name,
			FieldInfo: &fi,
			Ordinal:   fi.Nth,
		}
	}
	return fields, nil
}

func parseFieldInfo(raw json.RawMessage) (FieldInfo, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return FieldInfo{}, fmt.Errorf("%w: %w", ErrUnableToCastFieldInfo, err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return FieldInfo{}, ErrUnableToCastFieldInfo
	}

	var info rawFieldInfo
	seen := make(map[string]struct{}, 5)
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return FieldInfo{}, fmt.Errorf("%w: %w", ErrUnableToCastFieldInfo, err)
		}
		key, ok := keyTok.(string)
		if !ok {
			return FieldInfo{}, ErrUnableToCastFieldInfo
		}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return FieldInfo{}, fmt.Errorf("%w: %w", ErrUnableToCastFieldInfo, err)
		}

		attr, recognized := canonicalFieldInfoKey(key)
		if !recognized {
			continue
		}
		if _, exists := seen[attr]; exists {
			return FieldInfo{}, fmt.Errorf("%w: duplicate attribute %q", ErrUnableToCastFieldInfo, key)
		}
		seen[attr] = struct{}{}

		switch attr {
		case "nth":
			info.Nth = val
		case "isVLEncoded":
			if err := json.Unmarshal(val, &info.IsVLEncoded); err != nil {
				return FieldInfo{}, fmt.Errorf("%w: %w", ErrUnableToCastFieldInfo, err)
			}
		case "isSerialized":
			if err := json.Unmarshal(val, &info.IsSerialized); err != nil {
				return FieldInfo{}, fmt.Errorf("%w: %w", ErrUnableToCastFieldInfo, err)
			}
		case "isSigningField":
			if err := json.Unmarshal(val, &info.IsSigningField); err != nil {
				return FieldInfo{}, fmt.Errorf("%w: %w", ErrUnableToCastFieldInfo, err)
			}
		case "type":
			if err := json.Unmarshal(val, &info.Type); err != nil {
				return FieldInfo{}, fmt.Errorf("%w: %w", ErrUnableToCastFieldInfo, err)
			}
		}
	}

	endTok, err := dec.Token()
	if err != nil {
		return FieldInfo{}, fmt.Errorf("%w: %w", ErrUnableToCastFieldInfo, err)
	}
	if delim, ok := endTok.(json.Delim); !ok || delim != '}' {
		return FieldInfo{}, ErrUnableToCastFieldInfo
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return FieldInfo{}, fmt.Errorf("%w: trailing data", ErrUnableToCastFieldInfo)
	}

	nth, err := strconv.ParseInt(string(bytes.TrimSpace(info.Nth)), 10, 32)
	if err != nil {
		return FieldInfo{}, fmt.Errorf("%w: invalid nth", ErrUnableToCastFieldInfo)
	}
	if info.IsVLEncoded == nil {
		return FieldInfo{}, fmt.Errorf("%w: invalid isVLEncoded", ErrUnableToCastFieldInfo)
	}
	if info.IsSerialized == nil {
		return FieldInfo{}, fmt.Errorf("%w: invalid isSerialized", ErrUnableToCastFieldInfo)
	}
	if info.IsSigningField == nil {
		return FieldInfo{}, fmt.Errorf("%w: invalid isSigningField", ErrUnableToCastFieldInfo)
	}
	if info.Type == nil || *info.Type == "" {
		return FieldInfo{}, fmt.Errorf("%w: invalid type", ErrUnableToCastFieldInfo)
	}
	return FieldInfo{
		Nth:            int32(nth),
		IsVLEncoded:    *info.IsVLEncoded,
		IsSerialized:   *info.IsSerialized,
		IsSigningField: *info.IsSigningField,
		Type:           *info.Type,
	}, nil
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

func isValidUint16Code(code int32) bool {
	return code >= 0 && code <= math.MaxUint16
}

func isValidUInt16EnumCode(name string, code int32) bool {
	if isValidUint16Code(code) {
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
	createReverseTypeMaps()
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

func (d *Definitions) validateSpecialFields() error {
	expectedEnumWireTypes := map[string]string{
		"TransactionType":   "UInt16",
		"LedgerEntryType":   "UInt16",
		"TransactionResult": "UInt8",
		"PermissionValue":   "UInt32",
	}
	for fieldName, expectedType := range expectedEnumWireTypes {
		if fi, ok := d.Fields[fieldName]; ok && fi.Type != expectedType {
			return fmt.Errorf("%w: field %q must have type %s, got %s", ErrInvalidDefinitions, fieldName, expectedType, fi.Type)
		}
	}

	var hasSerializedObject, hasSerializedArray bool
	for _, fi := range d.Fields {
		if !fi.IsSerialized {
			continue
		}
		switch fi.Type {
		case "STObject":
			hasSerializedObject = true
		case "STArray":
			hasSerializedArray = true
		}
	}

	if err := d.validateContainerEndMarker("ObjectEndMarker", "STObject", hasSerializedObject); err != nil {
		return err
	}
	if err := d.validateContainerEndMarker("ArrayEndMarker", "STArray", hasSerializedArray); err != nil {
		return err
	}
	return nil
}

func (d *Definitions) validateContainerEndMarker(markerName, containerType string, required bool) error {
	fi, exists := d.Fields[markerName]
	if !exists {
		if required {
			return fmt.Errorf("%w: missing required %s for serialized %s fields", ErrInvalidDefinitions, markerName, containerType)
		}
		return nil
	}
	if fi.Type != containerType || fi.Nth != 1 || !fi.IsSerialized {
		return fmt.Errorf("%w: %s must be serialized %s with nth=1 (got type=%s, nth=%d, isSerialized=%t)",
			ErrInvalidDefinitions, markerName, containerType, fi.Type, fi.Nth, fi.IsSerialized)
	}
	return nil
}

// Initializes granular permissions and delegatable permissions mappings for account permission delegation.
func (d *Definitions) initializePermissions() error {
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
		if !isValidUint16Code(value) {
			continue
		}
		if _, exists := d.GranularPermissions[txType]; exists {
			return fmt.Errorf("%w: TRANSACTION_TYPES[%q] conflicts with granular permission", ErrInvalidDefinitions, txType)
		}
		d.DelegatablePermissions[txType] = value + 1
	}
	return nil
}
