//revive:disable:var-naming
package types

import (
	"encoding/json"
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// BookOffer describes a single order book offer. TakerGets and TakerPays
// are the remaining amounts. TakerGetsFunded and TakerPaysFunded are optional
// amounts that the owner's available funds can cover.
type BookOffer struct {
	// The unique ID for this ledger entry. In JSON, this field is represented with different names depending on the
	// context and API method. (Note, even though this is specified as "optional" in the code, every ledger entry
	// should have one unless it's legacy data from very early in the XRP Ledger's history.)
	Index types.Hash256 `json:"index,omitempty"`
	// Set of bit-flags for this ledger entry.
	Flags uint32
	// The value 0x006F, mapped to the string Offer, indicates that this is an Offer entry.
	LedgerEntryType ledger.EntryType
	// The address of the account that owns this Offer.
	Account types.Address
	// The ID of the Offer Directory that links to this Offer.
	BookDirectory types.Hash256
	// A hint indicating which page of the offer directory links to this entry, in case the
	// directory consists of multiple pages.
	BookNode string
	// Indicates the time after which this Offer is considered unfunded. See Specifying Time for details.
	Expiration uint32 `json:",omitempty"`
	// A hint indicating which page of the owner directory links to this entry, in case the directory consists of multiple pages.
	OwnerNode string
	// The identifying hash of the transaction that most recently modified this entry.
	PreviousTxnID types.Hash256
	// The index of the ledger that contains the transaction that most recently modified this object.
	PreviousTxnLgrSeq uint32
	// The Sequence value of the OfferCreate transaction that created this offer.
	// Used in combination with the Account to identify this offer.
	Sequence uint32
	// The remaining amount and type of currency requested by the Offer creator.
	TakerPays types.CurrencyAmount
	// The remaining amount and type of currency being provided by the Offer creator.
	TakerGets       types.CurrencyAmount
	OwnerFunds      string               `json:"owner_funds,omitempty"`
	TakerGetsFunded types.CurrencyAmount `json:"taker_gets_funded,omitempty"`
	TakerPaysFunded types.CurrencyAmount `json:"taker_pays_funded,omitempty"`
	Quality         string               `json:"quality,omitempty"`
	// The domain that the offer must be a part of.
	DomainID *string `json:",omitempty"`
	// An additional list of order book directories that this offer belongs to.
	AdditionalBooks []ledger.Book `json:",omitempty"`
}

// UnmarshalJSON decodes TakerPays, TakerGets, TakerPaysFunded, and TakerGetsFunded
// into concrete CurrencyAmount values and normalizes an empty DomainID string to nil.
func (o *BookOffer) UnmarshalJSON(data []byte) error {
	type bookOfferFields BookOffer
	var decoded struct {
		bookOfferFields
		TakerPays       json.RawMessage
		TakerGets       json.RawMessage
		TakerGetsFunded json.RawMessage `json:"taker_gets_funded,omitempty"`
		TakerPaysFunded json.RawMessage `json:"taker_pays_funded,omitempty"`
		DomainID        string
	}
	return queryjson.UnmarshalStruct(data, o, &decoded, func() error {
		if decoded.DomainID != "" {
			decoded.bookOfferFields.DomainID = &decoded.DomainID
		}

		pays, err := types.UnmarshalCurrencyAmount(decoded.TakerPays)
		if err != nil {
			return fmt.Errorf("BookOffer.TakerPays: %w", err)
		}
		gets, err := types.UnmarshalCurrencyAmount(decoded.TakerGets)
		if err != nil {
			return fmt.Errorf("BookOffer.TakerGets: %w", err)
		}
		getsFunded, err := types.UnmarshalCurrencyAmount(decoded.TakerGetsFunded)
		if err != nil {
			return fmt.Errorf("BookOffer.TakerGetsFunded: %w", err)
		}
		paysFunded, err := types.UnmarshalCurrencyAmount(decoded.TakerPaysFunded)
		if err != nil {
			return fmt.Errorf("BookOffer.TakerPaysFunded: %w", err)
		}

		decoded.bookOfferFields.TakerPays = pays
		decoded.bookOfferFields.TakerGets = gets
		decoded.bookOfferFields.TakerGetsFunded = getsFunded
		decoded.bookOfferFields.TakerPaysFunded = paysFunded
		*o = BookOffer(decoded.bookOfferFields)
		return nil
	})
}
