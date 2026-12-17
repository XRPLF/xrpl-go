// Package clio defines requests and responses for Clio-specific XRPL methods.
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

// NFTHistoryRequest retrieves transactions involving an NFT. Use -1 for
// either end of the available ledger range. Clio accepts validated ledger
// selectors and rejects "current" and "closed".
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

// Validate checks that NFTHistoryRequest uses a Clio-compatible ledger_index specifier
// and does not combine a point ledger selector (including common.Validated) with
// concrete ledger_index_min/ledger_index_max bounds.
func (r *NFTHistoryRequest) Validate() error {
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

// ############################################################################
// Response
// ############################################################################

// NFTHistoryTransactions represents one nft_history result. Read TxJSON and
// Meta for JSON or TxBlob and MetaBlob for binary. Dynamic maps preserve
// numbers as json.Number.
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
