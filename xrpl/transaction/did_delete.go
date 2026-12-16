package transaction

// DIDDelete deletes a DID ledger entry.
//
// Example:
//
//	{
//	    "TransactionType": "DIDDelete",
//	    "Account": "rp4pqYgrTAtdPHuZd1ZQWxrzx45jxYcZex",
//	    "Fee": "12",
//	    "Sequence": 391
//	}
type DIDDelete struct {
	BaseTx
}

// TxType returns the type of the transaction.
func (tx *DIDDelete) TxType() TxType {
	return DIDDeleteTx
}

// Flatten returns a flattened version of the transaction.
func (tx *DIDDelete) Flatten() FlatTransaction {
	flattened := tx.BaseTx.Flatten()
	flattened["TransactionType"] = tx.TxType().String()
	return flattened
}

// Validate validates the transaction.
func (tx *DIDDelete) Validate() (bool, error) {
	return tx.BaseTx.Validate()
}
