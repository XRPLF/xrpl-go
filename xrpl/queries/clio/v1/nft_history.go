// Package v1 contains version 1 CLIO server queries for XRPL.
package v1

import (
	"encoding/json"
	"errors"

	cliotypes "github.com/XRPLF/xrpl-go/xrpl/queries/clio/types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
)

// ############################################################################
// Request
// ############################################################################

// NFTHistoryRequest retrieves a list of transactions that involved the specified NFToken via the nft_history method.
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

// Method returns the RPC method name for the NFTHistoryRequest.
func (*NFTHistoryRequest) Method() string {
	return "nft_history"
}

// APIVersion returns the API version for the NFTHistoryRequest.
func (*NFTHistoryRequest) APIVersion() int {
	return version.RippledAPIV1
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

// NFTHistoryTransactions represents a single transaction entry in the NFT history response.
// In v1 binary mode, Clio returns a hex string in "meta", which is decoded into MetaBlob.
type NFTHistoryTransactions struct {
	Date        uint                          `json:"date,omitempty"`
	LedgerIndex uint                          `json:"ledger_index,omitempty"`
	Meta        transaction.TxMetadataBuilder `json:"meta,omitzero"`
	MetaBlob    string                        `json:"-"`
	Tx          transaction.FlatTransaction   `json:"tx,omitempty"`
	TxBlob      string                        `json:"tx_blob,omitempty"`
	Validated   bool                          `json:"validated"`
}

// UnmarshalJSON decodes both JSON-mode (object "meta") and binary-mode (string "meta") v1 entries.
func (t *NFTHistoryTransactions) UnmarshalJSON(data []byte) error {
	type fields NFTHistoryTransactions
	var aux struct {
		fields
		Meta queryjson.MetaField[transaction.TxMetadataBuilder] `json:"meta"`
	}
	return queryjson.UnmarshalStruct(data, t, &aux, func() error {
		decoded := NFTHistoryTransactions(aux.fields)
		decoded.Meta = aux.Meta.Object
		decoded.MetaBlob = aux.Meta.Blob
		*t = decoded
		return nil
	})
}

// MarshalJSON encodes NFTHistoryTransactions with either a binary string "meta" (when MetaBlob is set)
// or object "meta".
func (t NFTHistoryTransactions) MarshalJSON() ([]byte, error) {
	type fields NFTHistoryTransactions
	return json.Marshal(struct {
		fields
		Meta queryjson.MetaField[transaction.TxMetadataBuilder] `json:"meta,omitzero"`
	}{
		fields: fields(t),
		Meta:   queryjson.MetaField[transaction.TxMetadataBuilder]{Object: t.Meta, Blob: t.MetaBlob},
	})
}

// NFTHistoryResponse represents the response returned by the nft_history method.
type NFTHistoryResponse struct {
	NFTokenID      string                   `json:"nft_id"`
	LedgerIndexMin uint                     `json:"ledger_index_min,omitempty"`
	LedgerIndexMax uint                     `json:"ledger_index_max,omitempty"`
	Limit          uint                     `json:"limit,omitempty"`
	Marker         any                      `json:"marker,omitempty"`
	Transactions   []NFTHistoryTransactions `json:"transactions"`
	Validated      bool                     `json:"validated"`
}
