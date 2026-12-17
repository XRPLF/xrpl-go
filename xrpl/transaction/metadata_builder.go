package transaction

import "github.com/XRPLF/xrpl-go/xrpl/transaction/types"

// TxMetadataBuilder holds transaction metadata and the synthetic IDs supplied
// by the server. Use [TxMetadataBuilder.AsTxObjMeta] for the common fields.
type TxMetadataBuilder struct {
	AffectedNodes []AffectedNode `json:"AffectedNodes"`

	// PartialDeliveredAmount holds the protocol DeliveredAmount field when present.
	PartialDeliveredAmount any    `json:"DeliveredAmount,omitempty"`
	TransactionIndex       uint64 `json:"TransactionIndex"`
	TransactionResult      string `json:"TransactionResult"`
	// DeliveredAmount holds the API delivered_amount value, which can be "unavailable".
	DeliveredAmount any `json:"delivered_amount,omitempty"`

	// ParentBatchID is the hash of the parent Batch transaction when this transaction is executed as part of a batch.
	ParentBatchID *types.BatchID `json:"ParentBatchID,omitempty"`

	// rippled 1.11.0 or later.
	// Only available in: NFTokenMintMetadata, NFTokenAcceptOfferMetadata
	NFTokenID *types.NFTokenID `json:"nftoken_id,omitempty"`

	// OfferID identifies the offer created by an NFT mint or offer transaction.
	// Only available in: NFTokenMintMetadata, NFTokenCreateOfferMetadata
	OfferID *types.OfferID `json:"offer_id,omitempty"`

	// rippled 1.11.0 or later.
	// Only available in: NFTokenCancelOfferMetadata
	NFTokenIDs []types.NFTokenID `json:"nftoken_ids,omitempty"`

	// Only available in: MPTokenIssuanceCreate
	MPTIssuanceID *types.MPTIssuanceID `json:"mpt_issuance_id,omitempty"`
}

// AsPaymentMetadata returns the PaymentMetadata.
func (tmb TxMetadataBuilder) AsPaymentMetadata() PaymentMetadata {
	return PaymentMetadata{
		TxObjMeta: tmb.AsTxObjMeta(),
	}
}

// AsNFTokenMintMetadata includes the minted token ID and optional offer ID.
func (tmb TxMetadataBuilder) AsNFTokenMintMetadata() NFTokenMintMetadata {
	return NFTokenMintMetadata{
		TxObjMeta: tmb.AsTxObjMeta(),
		NFTokenID: tmb.NFTokenID,
		OfferID:   tmb.OfferID,
	}
}

// AsNFTokenCreateOfferMetadata returns the NFTokenCreateOfferMetadata.
func (tmb TxMetadataBuilder) AsNFTokenCreateOfferMetadata() NFTokenCreateOfferMetadata {
	return NFTokenCreateOfferMetadata{
		TxObjMeta: tmb.AsTxObjMeta(),
		OfferID:   tmb.OfferID,
	}
}

// AsNFTokenAcceptOfferMetadata returns the NFTokenAcceptOfferMetadata.
func (tmb TxMetadataBuilder) AsNFTokenAcceptOfferMetadata() NFTokenAcceptOfferMetadata {
	return NFTokenAcceptOfferMetadata{
		TxObjMeta: tmb.AsTxObjMeta(),
		NFTokenID: tmb.NFTokenID,
	}
}

// AsNFTokenCancelOfferMetadata returns the NFTokenCancelOfferMetadata.
func (tmb TxMetadataBuilder) AsNFTokenCancelOfferMetadata() NFTokenCancelOfferMetadata {
	return NFTokenCancelOfferMetadata{
		TxObjMeta:  tmb.AsTxObjMeta(),
		NFTokenIDs: tmb.NFTokenIDs,
	}
}

// AsMPTokenIssuanceCreateMetadata returns the MPTokenIssuanceCreateMetadata.
func (tmb TxMetadataBuilder) AsMPTokenIssuanceCreateMetadata() MPTokenIssuanceCreateMetadata {
	return MPTokenIssuanceCreateMetadata{
		TxObjMeta:     tmb.AsTxObjMeta(),
		MPTIssuanceID: tmb.MPTIssuanceID,
	}
}

// AsTxObjMeta returns the common metadata without synthetic IDs.
func (tmb TxMetadataBuilder) AsTxObjMeta() TxObjMeta {
	return TxObjMeta{
		AffectedNodes:          tmb.AffectedNodes,
		PartialDeliveredAmount: tmb.PartialDeliveredAmount,
		TransactionIndex:       tmb.TransactionIndex,
		TransactionResult:      tmb.TransactionResult,
		DeliveredAmount:        tmb.DeliveredAmount,
		ParentBatchID:          tmb.ParentBatchID,
	}
}
