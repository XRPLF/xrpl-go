// Package path contains path finding and order book queries for XRPL.
package path

import (
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// BookOffersRequest retrieves a list of offers (order book) between two currencies.
type BookOffersRequest struct {
	common.BaseRequest
	TakerGets   ledger.Asset           `json:"taker_gets"`
	TakerPays   ledger.Asset           `json:"taker_pays"`
	Taker       types.Address          `json:"taker,omitempty"`
	LedgerHash  common.LedgerHash      `json:"ledger_hash,omitempty"`
	LedgerIndex common.LedgerSpecifier `json:"ledger_index,omitempty"`
	Limit       int                    `json:"limit,omitempty"`
	Domain      *string                `json:"domain,omitempty"`
}

// Method returns the JSON-RPC method name for the BookOffersRequest.
func (*BookOffersRequest) Method() string {
	return "book_offers"
}

// APIVersion returns the supported API version for the BookOffersRequest.
func (*BookOffersRequest) APIVersion() int {
	return version.RippledAPIV2
}

// Validate checks that the BookOffersRequest is non-nil and its book asset selectors are well-formed.
func (r *BookOffersRequest) Validate() error {
	if r == nil {
		return pathtypes.ErrInvalidBookOffersRequest
	}
	if err := common.ValidateBookAsset(r.TakerGets); err != nil {
		return err
	}
	return common.ValidateBookAsset(r.TakerPays)
}

// UnmarshalJSON decodes BookOffersRequest, supporting numeric and named ledger_index specifiers.
func (r *BookOffersRequest) UnmarshalJSON(data []byte) error {
	type fields BookOffersRequest
	var aux struct {
		fields
		LedgerIndex queryjson.OptionalLedgerSpecifier `json:"ledger_index"`
	}
	return queryjson.UnmarshalStruct(data, r, &aux, func() error {
		decoded := BookOffersRequest(aux.fields)
		decoded.LedgerIndex = aux.LedgerIndex.Value
		*r = decoded
		return nil
	})
}

// ############################################################################
// Response
// ############################################################################

// BookOffersResponse contains the data returned by a BookOffersRequest, including the list of offers.
type BookOffersResponse struct {
	LedgerCurrentIndex common.LedgerIndex    `json:"ledger_current_index,omitempty"`
	LedgerIndex        common.LedgerIndex    `json:"ledger_index,omitempty"`
	LedgerHash         common.LedgerHash     `json:"ledger_hash,omitempty"`
	Offers             []pathtypes.BookOffer `json:"offers"`
	Validated          bool                  `json:"validated,omitempty"`
}
