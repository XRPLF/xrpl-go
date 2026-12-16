// Package clio provides types and requests for CLIO-specific XRPL queries.
package clio

import (
	"errors"

	cliotypes "github.com/XRPLF/xrpl-go/xrpl/queries/clio/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ############################################################################
// Request
// ############################################################################

// NFTHistoryRequest retrieves a list of transactions that involved the specified NFToken.
type NFTHistoryRequest struct {
	common.BaseRequest
	NFTokenID      string                 `json:"nft_id"`
	LedgerHash     common.LedgerHash      `json:"ledger_hash,omitempty"`
	LedgerIndex    common.LedgerSpecifier `json:"ledger_index,omitempty"`
	LedgerIndexMin int                    `json:"ledger_index_min,omitempty"`
	LedgerIndexMax int                    `json:"ledger_index_max,omitempty"`
	Binary         bool                   `json:"binary,omitempty"`
	Forward        bool                   `json:"forward,omitempty"`
	Limit          uint                   `json:"limit,omitempty"`
	Marker         any                    `json:"marker,omitempty"`
}

// Method returns the JSON-RPC method name for NFTHistoryRequest.
func (*NFTHistoryRequest) Method() string {
	return "nft_history"
}

// APIVersion returns the Rippled API version for NFTHistoryRequest.
func (*NFTHistoryRequest) APIVersion() int {
	return version.RippledAPIV2
}

// Validate checks that NFTHistoryRequest is non-nil, uses a Clio-compatible
// ledger_index specifier, and does not combine a point ledger selector (including
// common.Validated) with concrete ledger_index_min/ledger_index_max bounds.
func (r *NFTHistoryRequest) Validate() error {
	if r == nil {
		return cliotypes.ErrInvalidNFTHistoryRequest
	}
	if err := common.ValidateClioLedgerSpecifier(r.LedgerIndex); err != nil {
		return err
	}
	if r.LedgerIndexMin < -1 || r.LedgerIndexMax < -1 {
		return common.ErrInvalidLedgerRange
	}
	if err := common.ValidateLedgerRange(r.LedgerHash, r.LedgerIndex, r.LedgerIndexMin, r.LedgerIndexMax, false); err != nil {
		if errors.Is(err, common.ErrLedgerSelectorAndRange) {
			return cliotypes.ErrNFTHistoryLedgerAndRange
		}
		return err
	}
	return nil
}

// UnmarshalJSON decodes NFTHistoryRequest, supporting numeric and named ledger_index specifiers.
func (r *NFTHistoryRequest) UnmarshalJSON(data []byte) error {
	type fields NFTHistoryRequest
	var aux struct {
		fields
		LedgerIndex queryjson.OptionalLedgerSpecifier `json:"ledger_index"`
	}
	return queryjson.UnmarshalStruct(data, r, &aux, func() error {
		decoded := NFTHistoryRequest(aux.fields)
		decoded.LedgerIndex = aux.LedgerIndex.Value
		*r = decoded
		return nil
	})
}

// ############################################################################
// Response
// ############################################################################

// NFTHistoryTransactions represents a transaction record returned in NFTHistoryResponse.
type NFTHistoryTransactions struct {
	CloseTimeISO string                        `json:"close_time_iso,omitempty"`
	Date         uint                          `json:"date,omitempty"`
	Hash         types.Hash256                 `json:"hash,omitempty"`
	LedgerHash   common.LedgerHash             `json:"ledger_hash,omitempty"`
	LedgerIndex  uint                          `json:"ledger_index"`
	Meta         transaction.TxMetadataBuilder `json:"meta,omitzero"`
	MetaBlob     string                        `json:"meta_blob,omitempty"`
	TxJSON       transaction.FlatTransaction   `json:"tx_json,omitempty"`
	TxBlob       string                        `json:"tx_blob,omitempty"`
	Validated    bool                          `json:"validated"`
}

// UnmarshalJSON resets the receiver before decoding so reusing an NFTHistoryTransactions
// across JSON and binary responses never retains stale fields from the previous entry.
func (t *NFTHistoryTransactions) UnmarshalJSON(data []byte) error {
	type fields NFTHistoryTransactions
	var aux fields
	return queryjson.UnmarshalStruct(data, t, &aux, func() error {
		*t = NFTHistoryTransactions(aux)
		return nil
	})
}

// NFTHistoryResponse is the response returned by the nft_history method, containing matching transactions.
type NFTHistoryResponse struct {
	NFTokenID      string                   `json:"nft_id"`
	LedgerIndexMin uint                     `json:"ledger_index_min,omitempty"`
	LedgerIndexMax uint                     `json:"ledger_index_max,omitempty"`
	Limit          uint                     `json:"limit,omitempty"`
	Marker         any                      `json:"marker,omitempty"`
	Transactions   []NFTHistoryTransactions `json:"transactions"`
	Validated      bool                     `json:"validated"`
}
