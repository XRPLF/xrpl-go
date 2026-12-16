package clio

import (
	cliotypes "github.com/XRPLF/xrpl-go/xrpl/queries/clio/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// NFTsByIssuerRequest returns a list of NFToken objects issued by the specified account.
// The order of the NFTs is not associated with their mint date.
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

// Validate checks that NFTsByIssuerRequest is non-nil and uses a Clio-compatible
// ledger_index specifier.
func (r *NFTsByIssuerRequest) Validate() error {
	if r == nil {
		return cliotypes.ErrInvalidNFTsByIssuerRequest
	}
	return common.ValidateClioLedgerSpecifier(r.LedgerIndex)
}

// UnmarshalJSON decodes NFTsByIssuerRequest, supporting numeric and named ledger_index specifiers.
func (r *NFTsByIssuerRequest) UnmarshalJSON(data []byte) error {
	type fields NFTsByIssuerRequest
	var aux struct {
		fields
		LedgerIndex queryjson.OptionalLedgerSpecifier `json:"ledger_index"`
	}
	return queryjson.UnmarshalStruct(data, r, &aux, func() error {
		decoded := NFTsByIssuerRequest(aux.fields)
		decoded.LedgerIndex = aux.LedgerIndex.Value
		*r = decoded
		return nil
	})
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
