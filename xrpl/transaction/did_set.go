package transaction

const (
	// DIDSetMaxDataBytes is the maximum decoded byte length of the Data field (kMaxDidDataLength in rippled).
	DIDSetMaxDataBytes = 256
	// DIDSetMaxDIDDocumentBytes is the maximum decoded byte length of the DIDDocument field (kMaxDidDocumentLength in rippled).
	DIDSetMaxDIDDocumentBytes = 256
	// DIDSetMaxURIBytes is the maximum decoded byte length of the URI field (kMaxDidUriLength in rippled).
	DIDSetMaxURIBytes = 256
)

// DIDSet creates or updates a DID ledger entry, setting Data, DIDDocument, or URI. (Requires the DID amendment)
//
// Example:
// ```json
//
//	{
//	    "TransactionType": "DIDSet",
//	    "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
//	    "Fee": "10",
//	    "Sequence": 391,
//	    "URI": "697...",
//	    "Data": "...",
//	    "SigningPubKey": "0330..."
//	}
//
// ```
type DIDSet struct {
	BaseTx
	// The public attestations of identity credentials associated with the DID.
	Data string `json:",omitempty"`
	// The DID document associated with the DID.
	DIDDocument string `json:",omitempty"`
	// The URI associated with the DID.
	URI string `json:",omitempty"`
}

// TxType returns the type of the transaction.
func (tx *DIDSet) TxType() TxType {
	return DIDSetTx
}

// Flatten returns a flattened version of the transaction.
func (tx *DIDSet) Flatten() FlatTransaction {
	flattened := tx.BaseTx.Flatten()
	flattened["TransactionType"] = tx.TxType().String()

	if tx.Data != "" {
		flattened["Data"] = tx.Data
	}

	if tx.DIDDocument != "" {
		flattened["DIDDocument"] = tx.DIDDocument
	}

	if tx.URI != "" {
		flattened["URI"] = tx.URI
	}

	return flattened
}

// Validate checks DIDSet transaction fields and returns false with an error if invalid.
func (tx *DIDSet) Validate() (bool, error) {
	if ok, err := tx.BaseTx.Validate(); !ok {
		return false, err
	}

	if tx.Data == "" && tx.DIDDocument == "" && tx.URI == "" {
		return false, ErrDIDSetMustSetEitherDataOrDIDDocumentOrURI
	}

	if tx.Data != "" && !isHexBlobUpTo(tx.Data, DIDSetMaxDataBytes) {
		return false, ErrDIDSetInvalidData
	}

	if tx.DIDDocument != "" && !isHexBlobUpTo(tx.DIDDocument, DIDSetMaxDIDDocumentBytes) {
		return false, ErrDIDSetInvalidDIDDocument
	}

	if tx.URI != "" && !isHexBlobUpTo(tx.URI, DIDSetMaxURIBytes) {
		return false, ErrDIDSetInvalidURI
	}

	return true, nil
}
