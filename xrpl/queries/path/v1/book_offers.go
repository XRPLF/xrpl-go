// Package v1 contains version 1 path finding queries for XRPL.
package v1

import (
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// BookOffersRequest is the request type for the book_offers command.
// It retrieves a list of order book offers between two currencies.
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

// APIVersion returns the API version required by the BookOffersRequest.
func (*BookOffersRequest) APIVersion() int {
	return version.RippledAPIV1
}

// Validate checks that the BookOffersRequest book asset selectors are well-formed.
func (r *BookOffersRequest) Validate() error {
	return common.ValidateBook(r.TakerGets, r.TakerPays)
}

// ############################################################################
// Response
// ############################################################################

// BookOffersResponse is the response type returned by the book_offers command.
// It contains ledger details and a list of offers matched.
type BookOffersResponse struct {
	LedgerCurrentIndex common.LedgerIndex    `json:"ledger_current_index,omitempty"`
	LedgerIndex        common.LedgerIndex    `json:"ledger_index,omitempty"`
	LedgerHash         common.LedgerHash     `json:"ledger_hash,omitempty"`
	Offers             []pathtypes.BookOffer `json:"offers"`
	Validated          *bool                 `json:"validated,omitempty"`
}
