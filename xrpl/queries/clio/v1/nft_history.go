// Package v1 contains version 1 CLIO server queries for XRPL.
package v1

import (
	"encoding/json"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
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
	LedgerIndexMin uint                   `json:"ledger_index_min,omitempty"`
	LedgerIndexMax uint                   `json:"ledger_index_max,omitempty"`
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

// Validate checks the NFTHistoryRequest for correctness.
// TODO: Implement V2
func (*NFTHistoryRequest) Validate() error {
	return nil
}

// ############################################################################
// Response
// ############################################################################

// NFTHistoryTransactions represents a single transaction entry in the NFT history response.
// In v1 binary mode, Clio returns a hex string in "meta", which is decoded into MetaBlob.
type NFTHistoryTransactions struct {
	Date        uint                        `json:"date,omitempty"`
	LedgerIndex uint                        `json:"ledger_index,omitempty"`
	Meta        transaction.TxObjMeta       `json:"meta,omitzero"`
	MetaBlob    string                      `json:"-"`
	Tx          transaction.FlatTransaction `json:"tx,omitempty"`
	TxBlob      string                      `json:"tx_blob,omitempty"`
	Validated   bool                        `json:"validated"`
}

// UnmarshalJSON decodes both JSON-mode (object "meta") and binary-mode (string "meta") v1 entries.
func (t *NFTHistoryTransactions) UnmarshalJSON(data []byte) error {
	type nftHistoryTxAlias NFTHistoryTransactions
	var aux struct {
		nftHistoryTxAlias
		Meta json.RawMessage `json:"meta"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	decoded := NFTHistoryTransactions(aux.nftHistoryTxAlias)
	if err := common.UnmarshalMetaOrBlob(aux.Meta, &decoded.Meta, &decoded.MetaBlob); err != nil {
		return err
	}

	*t = decoded
	return nil
}

// MarshalJSON encodes NFTHistoryTransactions with either a binary string "meta" (when MetaBlob is set)
// or object "meta".
func (t NFTHistoryTransactions) MarshalJSON() ([]byte, error) {
	type nftHistoryTxAlias NFTHistoryTransactions
	if t.MetaBlob != "" {
		return json.Marshal(struct {
			nftHistoryTxAlias
			Meta string `json:"meta"`
		}{
			nftHistoryTxAlias: nftHistoryTxAlias(t),
			Meta:              t.MetaBlob,
		})
	}
	return json.Marshal(nftHistoryTxAlias(t))
}

// NFTHistoryResponse represents the response returned by the nft_history method.
type NFTHistoryResponse struct {
	NFTokenID      string                   `json:"nft_id"`
	LedgerIndexMin uint                     `json:"ledger_index_min,omitempty"`
	LedgerIndexMax uint                     `json:"ledger_index_max,omitempty"`
	Limit          uint                     `json:"limit,omitempty"`
	Marker         any                      `json:"marker,omitempty"`
	Transactions   []NFTHistoryTransactions `json:"transactions"`
	Validated      bool                     `json:"validated,omitempty"`
}
