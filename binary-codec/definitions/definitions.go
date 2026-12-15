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
	Types              json.RawMessage          `json:"TYPES"`
	LedgerEntryTypes   json.RawMessage          `json:"LEDGER_ENTRY_TYPES"`
	LedgerEntryFormats map[string][]FormatField `json:"LEDGER_ENTRY_FORMATS"`
	Fields             json.RawMessage          `json:"FIELDS"`
	TransactionResults json.RawMessage          `json:"TRANSACTION_RESULTS"`
	TransactionTypes   json.RawMessage          `json:"TRANSACTION_TYPES"`
}

// LoadDefinitions parses a JSON definitions document (matching definitions.json or
// the result of a server_definitions RPC call) into a standalone Definitions instance.
// It does not modify the package singleton returned by Get.
func LoadDefinitions(jsonBytes []byte) (*Definitions, error) {
	if len(bytes.TrimSpace(jsonBytes)) == 0 {
		return nil, fmt.Errorf("%w: empty input", ErrInvalidDefinitions)
	}

	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	var data definitionsDoc
	if err := dec.Decode(&data); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidDefinitions, err)
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: trailing data after JSON document", ErrInvalidDefinitions)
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
	d.initializePermissions()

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
	Nth            json.RawMessage `json:"nth"`
	IsVLEncoded    *bool           `json:"isVLEncoded"`
	IsSerialized   *bool           `json:"isSerialized"`
	IsSigningField *bool           `json:"isSigningField"`
	Type           *string         `json:"type"`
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
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return FieldInfo{}, ErrUnableToCastFieldInfo
	}
	var info rawFieldInfo
	if err := json.Unmarshal(trimmed, &info); err != nil {
		return FieldInfo{}, fmt.Errorf("%w: %w", ErrUnableToCastFieldInfo, err)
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
