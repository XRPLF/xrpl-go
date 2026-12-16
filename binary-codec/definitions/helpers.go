package definitions

import (
	"math"

	"github.com/XRPLF/xrpl-go/pkg/typecheck"
)

// GetTypeNameByFieldName returns the serialization data type for the given field name.
func (d *Definitions) GetTypeNameByFieldName(n string) (string, error) {
	fi, ok := d.Fields[n]

	if !ok {
		return "", &NotFoundError{
			Instance: "FieldName",
			Input:    n,
		}
	}

	return fi.Type, nil
}

// GetTypeCodeByTypeName returns the type code associated with the given type name.
func (d *Definitions) GetTypeCodeByTypeName(n string) (int32, error) {
	typeCode, ok := d.Types[n]

	if !ok {
		return 0, &NotFoundError{
			Instance: "TypeName",
			Input:    n,
		}
	}
	return typeCode, nil
}

// GetTypeCodeByFieldName returns the type code associated with the given field name.
func (d *Definitions) GetTypeCodeByFieldName(n string) (int32, error) {
	typeName, err := d.GetTypeNameByFieldName(n)
	if err != nil {
		return 0, err
	}

	return d.Types[typeName], nil
}

// GetFieldCodeByFieldName returns the field code associated with the given field name.
func (d *Definitions) GetFieldCodeByFieldName(n string) (int32, error) {
	fi, ok := d.Fields[n]

	if !ok {
		return 0, &NotFoundError{
			Instance: "FieldName",
			Input:    n,
		}
	}

	return fi.Nth, nil
}

// GetFieldHeaderByFieldName returns the field header struct associated with the given field name.
func (d *Definitions) GetFieldHeaderByFieldName(n string) (*FieldHeader, error) {
	fi, ok := d.Fields[n]

	if !ok {
		return nil, &NotFoundError{
			Instance: "FieldName",
			Input:    n,
		}
	}

	return fi.FieldHeader, nil
}

// GetFieldNameByFieldHeader returns the field name associated with the given field header struct.
func (d *Definitions) GetFieldNameByFieldHeader(fh FieldHeader) (string, error) {
	fim, ok := d.FieldIDNameMap[fh]

	if !ok {
		return "", &NotFoundErrorFieldHeader{
			Instance: "FieldHeader",
			Input:    fh,
		}
	}
	return fim, nil
}

// GetFieldInfoByFieldName returns the field info struct associated with the given field name.
func (d *Definitions) GetFieldInfoByFieldName(n string) (*FieldInfo, error) {
	fi, ok := d.Fields[n]

	if !ok {
		return nil, &NotFoundError{
			Instance: "FieldName",
			Input:    n,
		}
	}

	return fi.FieldInfo, nil
}

// GetFieldInstanceByFieldName returns the field instance struct associated with the given field name.
func (d *Definitions) GetFieldInstanceByFieldName(n string) (*FieldInstance, error) {
	fi, ok := d.Fields[n]

	if !ok {
		return nil, &NotFoundError{
			Instance: "FieldName",
			Input:    n,
		}
	}
	return fi, nil
}

func lookupUint16EnumCode(byName map[string]int32, instance, name string) (uint16, error) {
	code, ok := byName[name]
	if !ok || !isValidUint16Code(code) {
		return 0, &NotFoundError{
			Instance: instance,
			Input:    name,
		}
	}
	//nolint:gosec // G115: code is range-checked by isValidUint16Code above
	return uint16(code), nil
}

func lookupUint16EnumName(
	useIndex bool,
	index map[int32]string,
	byName map[string]int32,
	instance string,
	code int32,
) (string, error) {
	if isValidUint16Code(code) {
		if useIndex {
			if name, ok := index[code]; ok {
				return name, nil
			}
		} else {
			for name, entryCode := range byName {
				if entryCode == code {
					return name, nil
				}
			}
		}
	}
	return "", &NotFoundErrorInt{
		Instance: instance,
		Input:    code,
	}
}

// GetTransactionTypeCodeByTransactionTypeName returns the transaction type code associated with the transaction type name.
func (d *Definitions) GetTransactionTypeCodeByTransactionTypeName(n string) (int32, error) {
	code, err := lookupUint16EnumCode(d.TransactionTypes, "TransactionTypeName", n)
	if err != nil {
		return 0, err
	}
	return int32(code), nil
}

// GetTransactionTypeNameByTransactionTypeCode returns the transaction type name associated with the transaction type code.
func (d *Definitions) GetTransactionTypeNameByTransactionTypeCode(c int32) (string, error) {
	return lookupUint16EnumName(d == d.reverseIndexOwner && d.transactionTypeNamesByCode != nil, d.transactionTypeNamesByCode, d.TransactionTypes, "TransactionTypeCode", c)
}

func resolveUint16Enum(
	value any,
	codeByName func(string) (uint16, error),
	nameByCode func(int32) (string, error),
) (string, uint16, error) {
	if name, ok := typecheck.ToString(value); ok {
		code, err := codeByName(name)
		if err != nil {
			return "", 0, err
		}
		return name, code, nil
	}
	if code, ok := typecheck.ToUint32(value); ok && code <= math.MaxUint16 {
		name, err := nameByCode(int32(code))
		if err != nil {
			return "", 0, err
		}
		return name, uint16(code), nil
	}
	return "", 0, ErrInvalidEnumValue
}

// ResolveTransactionType resolves a JSON TransactionType value (a plain or
// named string excluding json.Number, or a uint16 numeric code) to its
// canonical transaction type name and uint16 wire code.
func (d *Definitions) ResolveTransactionType(value any) (string, uint16, error) {
	return resolveUint16Enum(
		value,
		func(name string) (uint16, error) {
			return lookupUint16EnumCode(d.TransactionTypes, "TransactionTypeName", name)
		},
		d.GetTransactionTypeNameByTransactionTypeCode,
	)
}

// TransactionTypeName resolves a JSON TransactionType value (a plain or named
// string excluding json.Number, or a uint16 numeric code) to its canonical
// transaction type name in d.TransactionTypes. It returns ("", false) for
// unknown, negative sentinel (such as "Invalid"), or unsupported values.
func (d *Definitions) TransactionTypeName(value any) (string, bool) {
	name, _, err := d.ResolveTransactionType(value)
	return name, err == nil
}

// GetTransactionResultNameByTransactionResultTypeCode returns the transaction result name associated with the transaction result type code.
func (d *Definitions) GetTransactionResultNameByTransactionResultTypeCode(c int32) (string, error) {
	for txResultName, code := range d.TransactionResults {
		if code == c {
			return txResultName, nil
		}
	}

	return "", &NotFoundErrorInt{
		Instance: "TransactionResultTypeCode",
		Input:    c,
	}
}

// GetTransactionResultTypeCodeByTransactionResultName returns the transaction result type code associated with the transaction result name.
func (d *Definitions) GetTransactionResultTypeCodeByTransactionResultName(n string) (int32, error) {
	txResultTypeCode, ok := d.TransactionResults[n]

	if !ok {
		return 0, &NotFoundError{
			Instance: "TransactionResultName",
			Input:    n,
		}
	}
	return txResultTypeCode, nil
}

// GetLedgerEntryTypeCodeByLedgerEntryTypeName returns the ledger entry type code associated with the ledger entry type name.
func (d *Definitions) GetLedgerEntryTypeCodeByLedgerEntryTypeName(n string) (int32, error) {
	code, err := lookupUint16EnumCode(d.LedgerEntryTypes, "LedgerEntryTypeName", n)
	if err != nil {
		return 0, err
	}
	return int32(code), nil
}

// GetLedgerEntryTypeNameByLedgerEntryTypeCode returns the ledger entry type name associated with the ledger entry type code.
func (d *Definitions) GetLedgerEntryTypeNameByLedgerEntryTypeCode(c int32) (string, error) {
	return lookupUint16EnumName(d == d.reverseIndexOwner && d.ledgerEntryTypeNamesByCode != nil, d.ledgerEntryTypeNamesByCode, d.LedgerEntryTypes, "LedgerEntryTypeCode", c)
}

// ResolveLedgerEntryType resolves a JSON LedgerEntryType value (a plain or
// named string excluding json.Number, or a uint16 numeric code) to its
// canonical ledger entry type name and uint16 wire code.
func (d *Definitions) ResolveLedgerEntryType(value any) (string, uint16, error) {
	return resolveUint16Enum(
		value,
		func(name string) (uint16, error) {
			return lookupUint16EnumCode(d.LedgerEntryTypes, "LedgerEntryTypeName", name)
		},
		d.GetLedgerEntryTypeNameByLedgerEntryTypeCode,
	)
}

// LedgerEntryTypeName resolves a JSON LedgerEntryType value (a plain or named
// string excluding json.Number, or a uint16 numeric code) to its canonical
// ledger entry type name in d.LedgerEntryTypes. It returns ("", false) for
// unknown, negative sentinel (such as "Invalid"), or unsupported values.
func (d *Definitions) LedgerEntryTypeName(value any) (string, bool) {
	name, _, err := d.ResolveLedgerEntryType(value)
	return name, err == nil
}

// GetDelegatablePermissionValueByName returns the delegatable permission value associated with the permission name.
func (d *Definitions) GetDelegatablePermissionValueByName(n string) (int32, error) {
	permissionValue, ok := d.DelegatablePermissions[n]

	if !ok {
		return 0, &NotFoundError{
			Instance: "DelegatablePermissionName",
			Input:    n,
		}
	}
	return permissionValue, nil
}

// GetDelegatablePermissionNameByValue returns the delegatable permission name associated with the permission value.
func (d *Definitions) GetDelegatablePermissionNameByValue(v int32) (string, error) {
	for permissionName, value := range d.DelegatablePermissions {
		if value == v {
			return permissionName, nil
		}
	}

	return "", &NotFoundErrorInt{
		Instance: "DelegatablePermissionValue",
		Input:    v,
	}
}
