package clio

import (
	cliotypes "github.com/XRPLF/xrpl-go/xrpl/queries/clio/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// NFTsByIssuerRequest lists NFTs from an issuer. A nil NftTaxon selects
// all taxons. A pointer to zero selects taxon zero. The order does not
// indicate the mint date.
type NFTsByIssuerRequest struct {
	common.BaseRequest
	Issuer      types.Address          `json:"issuer"`
	LedgerHash  common.LedgerHash      `json:"ledger_hash,omitempty"`
	LedgerIndex common.LedgerSpecifier `json:"ledger_index,omitempty"`
	Marker      any                    `json:"marker,omitempty"`
	Limit       int                    `json:"limit,omitempty"`
	NftTaxon    *uint32                `json:"nft_taxon,omitempty"`
}

// Method returns the JSON-RPC method name for NFTsByIssuerRequest.
func (*NFTsByIssuerRequest) Method() string {
	return "nfts_by_issuer"
}

// APIVersion returns the Rippled API version for NFTsByIssuerRequest.
func (*NFTsByIssuerRequest) APIVersion() int {
	return version.RippledAPIV2
}

// Validate checks that NFTsByIssuerRequest uses a Clio-compatible ledger_index specifier.
func (r *NFTsByIssuerRequest) Validate() error {
	return common.ValidateClioLedgerSpecifier(r.LedgerIndex)
}

// ############################################################################
// Response
// ############################################################################

// NFTsByIssuerResponse is the response returned by the nfts_by_issuer method, containing issued NFToken data.
type NFTsByIssuerResponse struct {
	Issuer       types.Address       `json:"issuer"`
	LedgerIndex  common.LedgerIndex  `json:"ledger_index,omitempty"`
	NFTs         []cliotypes.NFToken `json:"nfts"`
	Marker       any                 `json:"marker,omitempty"`
	Limit        int                 `json:"limit,omitempty"`
	NFTokenTaxon *uint32             `json:"nft_taxon,omitempty"`
	Validated    bool                `json:"validated"`
}
