package transaction

// MPTokenIssuanceDestroy removes an MPTokenIssuance object and releases its owner reserve.
// Only the issuer can destroy the issuance. OutstandingAmount must be zero,
// and LockedAmount must be absent or zero. Holders with zero balances do not prevent removal.
//
// Example:
//
//	{
//	    "TransactionType": "MPTokenIssuanceDestroy",
//	    "Account": "rwaYngyMnjWrWcLw3A9kzmLLQnjNAkAzvk",
//	    "Fee": "10",
//	    "MPTokenIssuanceID": "000004C463C52827307480341125DA0577DEFC38405B0E3E"
//	}
type MPTokenIssuanceDestroy struct {
	BaseTx
	// Identifies the MPTokenIssuance object to be removed by the transaction.
	MPTokenIssuanceID string
}

// TxType returns the type of the transaction (MPTokenIssuanceDestroy).
func (*MPTokenIssuanceDestroy) TxType() TxType {
	return MPTokenIssuanceDestroyTx
}

// Flatten returns the flattened map of the MPTokenIssuanceDestroy transaction.
func (m *MPTokenIssuanceDestroy) Flatten() FlatTransaction {
	flattened := m.BaseTx.Flatten()

	flattened["TransactionType"] = m.TxType().String()

	flattened["MPTokenIssuanceID"] = m.MPTokenIssuanceID

	return flattened
}

// Validate validates the MPTokenIssuanceDestroy transaction ensuring all fields are correct.
func (m *MPTokenIssuanceDestroy) Validate() (bool, error) {
	ok, err := m.BaseTx.Validate()
	if err != nil || !ok {
		return false, err
	}

	if _, ok := decodeMPTIssuanceID(m.MPTokenIssuanceID); !ok {
		return false, ErrInvalidMPTokenIssuanceIDDestroy
	}

	return true, nil
}
