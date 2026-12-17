// Package path contains path finding and order book queries for XRPL.
package path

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

// BookOffersRequest selects one side of an order book. TakerGets is the
// asset the taker receives and TakerPays is the asset the taker provides.
// Use MPTIssuanceID alone for an MPT, or Currency and Issuer for a trust
// line token. XRP has no issuer.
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

// Validate checks both assets and rejects a pair that identifies the
// same asset, even when the currency encodings differ.
func (r *BookOffersRequest) Validate() error {
	return common.ValidateBook(r.TakerGets, r.TakerPays)
}

// ############################################################################
// Response
// ############################################################################

// BookOffersResponse holds matching offers and the ledger used for the query.
// A nil Validated means the server did not include a validation status.
type BookOffersResponse struct {
	LedgerCurrentIndex common.LedgerIndex    `json:"ledger_current_index,omitempty"`
	LedgerIndex        common.LedgerIndex    `json:"ledger_index,omitempty"`
	LedgerHash         common.LedgerHash     `json:"ledger_hash,omitempty"`
	Offers             []pathtypes.BookOffer `json:"offers"`
	Validated          *bool                 `json:"validated,omitempty"`
}
