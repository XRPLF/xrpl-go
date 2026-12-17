package ledger

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/XRPLF/xrpl-go/pkg/typecheck"
)

//go:generate go run ../internal/cmd/currencyamountgen -out=zz_currency_amount_unmarshal_gen.go

// EntryType represents the type of a ledger entry as a string identifier.
type EntryType string

// EntryType constants define all supported ledger entry types.
const (
	AccountRootEntry        EntryType = "AccountRoot"
	AmendmentsEntry         EntryType = "Amendments"
	AMMEntry                EntryType = "AMM"
	CheckEntry              EntryType = "Check"
	CredentialEntry         EntryType = "Credential"
	DelegateEntry           EntryType = "Delegate"
	DepositPreauthObjEntry  EntryType = "DepositPreauth"
	DIDEntry                EntryType = "DID"
	DirectoryNodeEntry      EntryType = "DirectoryNode"
	EscrowEntry             EntryType = "Escrow"
	FeeSettingsEntry        EntryType = "FeeSettings"
	LedgerHashesEntry       EntryType = "LedgerHashes"
	LoanEntry               EntryType = "Loan"
	LoanBrokerEntry         EntryType = "LoanBroker"
	MPTokenEntry            EntryType = "MPToken"
	MPTokenIssuanceEntry    EntryType = "MPTokenIssuance" // #nosec G101
	NegativeUNLEntry        EntryType = "NegativeUNL"
	NFTokenOfferEntry       EntryType = "NFTokenOffer"
	NFTokenPageEntry        EntryType = "NFTokenPage"
	OfferEntry              EntryType = "Offer"
	OracleEntry             EntryType = "Oracle"
	PayChannelEntry         EntryType = "PayChannel"
	PermissionedDomainEntry EntryType = "PermissionedDomain"
	RippleStateEntry        EntryType = "RippleState"
	SignerListEntry         EntryType = "SignerList"
	SponsorshipEntry        EntryType = "Sponsorship"
	TicketEntry             EntryType = "Ticket"
	VaultEntry              EntryType = "Vault"
)

// FlatLedgerObject represents a generic ledger entry as a flat map of field names to values.
type FlatLedgerObject map[string]any

// EntryType returns the LedgerEntryType stored as a plain or named string.
func (f FlatLedgerObject) EntryType() EntryType {
	t, _ := typecheck.ToString(f["LedgerEntryType"])
	return EntryType(t)
}

// Decode decodes the object into the ledger entry model that its LedgerEntryType
// names, such as *AccountRoot. It returns ErrUnrecognizedLedgerObjectType if
// LedgerEntryType is missing or names a type that has no model.
func (f FlatLedgerObject) Decode() (Object, error) {
	entry, err := EmptyLedgerObject(string(f.EntryType()))
	if err != nil {
		return nil, err
	}
	if err := f.DecodeInto(entry); err != nil {
		return nil, err
	}
	return entry, nil
}

// DecodeInto decodes the object into dst, a non-nil pointer to the ledger entry
// model that the object's LedgerEntryType names, such as *AccountRoot. It returns
// ErrInvalidDecodeDestination if dst is nil or is not a pointer, and
// ErrEntryTypeMismatch if LedgerEntryType is missing or names another type.
// It replaces *dst only on success, so a reused dst keeps no fields of an earlier entry.
func (f FlatLedgerObject) DecodeInto(dst Object) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("%w: got %T", ErrInvalidDecodeDestination, dst)
	}
	want := dst.EntryType()
	if got := f.EntryType(); got == "" || got != want {
		return fmt.Errorf("%w: got %q, want %q", ErrEntryTypeMismatch, got, want)
	}
	data, err := json.Marshal(f)
	if err != nil {
		return fmt.Errorf("decode %s: %w", want, err)
	}
	decoded := reflect.New(v.Type().Elem())
	if err := json.Unmarshal(data, decoded.Interface()); err != nil {
		return fmt.Errorf("decode %s: %w", want, err)
	}
	v.Elem().Set(decoded.Elem())
	return nil
}

// Object represents a generic ledger entry object with an EntryType method.
type Object interface {
	EntryType() EntryType
}

// EmptyLedgerObject returns a new empty ledger object matching the given entry type string.
// Returns an error if the entry type is unrecognized.
func EmptyLedgerObject(t string) (Object, error) {
	switch EntryType(t) {
	case AccountRootEntry:
		return &AccountRoot{}, nil
	case AmendmentsEntry:
		return &Amendments{}, nil
	case AMMEntry:
		return &AMM{}, nil
	case CheckEntry:
		return &Check{}, nil
	case CredentialEntry:
		return &Credential{}, nil
	case DelegateEntry:
		return &Delegate{}, nil
	case DepositPreauthObjEntry:
		return &DepositPreauthObj{}, nil
	case DIDEntry:
		return &DID{}, nil
	case DirectoryNodeEntry:
		return &DirectoryNode{}, nil
	case EscrowEntry:
		return &Escrow{}, nil
	case FeeSettingsEntry:
		return &FeeSettings{}, nil
	case MPTokenEntry:
		return &MPToken{}, nil
	case MPTokenIssuanceEntry:
		return &MPTokenIssuance{}, nil
	case LedgerHashesEntry:
		return &Hashes{}, nil
	case LoanEntry:
		return &Loan{}, nil
	case LoanBrokerEntry:
		return &LoanBroker{}, nil
	case NegativeUNLEntry:
		return &NegativeUNL{}, nil
	case NFTokenOfferEntry:
		return &NFTokenOffer{}, nil
	case NFTokenPageEntry:
		return &NFTokenPage{}, nil
	case OfferEntry:
		return &Offer{}, nil
	case OracleEntry:
		return &Oracle{}, nil
	case PayChannelEntry:
		return &PayChannel{}, nil
	case PermissionedDomainEntry:
		return &PermissionedDomain{}, nil
	case RippleStateEntry:
		return &RippleState{}, nil
	case SignerListEntry:
		return &SignerList{}, nil
	case SponsorshipEntry:
		return &Sponsorship{}, nil
	case TicketEntry:
		return &Ticket{}, nil
	case VaultEntry:
		return &Vault{}, nil
	}
	return nil, ErrUnrecognizedLedgerObjectType{
		Type: t,
	}
}
