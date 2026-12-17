package transaction

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	minBatchTransactionCount = 2
	maxBatchTransactionCount = 8

	// TfAllOrNothing if this flag is set, all transactions in the batch must succeed for any of them to be applied.
	TfAllOrNothing uint32 = 0x00010000
	// TfOnlyOne if this flag is set, at most one transaction in the batch will be applied.
	TfOnlyOne uint32 = 0x00020000
	// TfUntilFailure if this flag is set, transactions in the batch are applied in order until one fails.
	TfUntilFailure uint32 = 0x00040000
	// TfIndependent if this flag is set, each transaction in the batch is applied independently.
	TfIndependent uint32 = 0x00080000
)

// Batch groups two to eight inner transactions. Choose one execution mode,
// for example TfAllOrNothing to apply all the transactions atomically.
//
// Example:
//
//	{
//	    "TransactionType": "Batch",
//	    "Account": "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
//	    "Fee": "100",
//	    "Flags": 65536,
//	    "Sequence": 1,
//	    "RawTransactions": [
//	        {
//	            "RawTransaction": {
//	                "TransactionType": "Payment",
//	                "Account": "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
//	                "Amount": "1000000",
//	                "Destination": "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
//	                "Flags": 1073741824,
//	                "Sequence": 2,
//	                "Fee": "0",
//	                "SigningPubKey": ""
//	            }
//	        },
//	        {
//	            "RawTransaction": {
//	                "TransactionType": "Payment",
//	                "Account": "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
//	                "Amount": "2000000",
//	                "Destination": "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
//	                "Flags": 1073741824,
//	                "Sequence": 3,
//	                "Fee": "0",
//	                "SigningPubKey": ""
//	            }
//	        }
//	    ]
//	}
type Batch struct {
	BaseTx
	// Array of transactions to be executed as part of this batch.
	RawTransactions []RawTransaction `json:"RawTransactions"`
	// Additional accounts that authorize the inner transactions. Exclude the outer Account.
	BatchSigners []types.BatchSigner `json:"BatchSigners,omitempty"`
}

// TxType returns the type of the transaction (Batch).
func (*Batch) TxType() TxType {
	return BatchTx
}

// **********************************
// Batch Flags
// **********************************

// SetAllOrNothingFlag sets the TfAllOrNothing flag.
//
// AllOrNothing: Execute all transactions in the batch or none at all.
// If any transaction fails, the entire batch fails.
func (b *Batch) SetAllOrNothingFlag() {
	b.Flags |= TfAllOrNothing
}

// SetOnlyOneFlag sets the TfOnlyOne flag.
//
// OnlyOne: Execute only the first transaction that succeeds.
// Stop execution after the first successful transaction.
func (b *Batch) SetOnlyOneFlag() {
	b.Flags |= TfOnlyOne
}

// SetUntilFailureFlag sets the TfUntilFailure flag.
//
// UntilFailure: Execute transactions until one fails.
// Stop execution at the first failed transaction.
func (b *Batch) SetUntilFailureFlag() {
	b.Flags |= TfUntilFailure
}

// SetIndependentFlag sets the TfIndependent flag.
//
// Independent: Execute all transactions independently.
// The failure of one transaction does not affect others.
func (b *Batch) SetIndependentFlag() {
	b.Flags |= TfIndependent
}

// Flatten returns the flattened map of the Batch transaction.
// Autofill mutates the returned map and replaces RawTransactions with deep copies,
// so neither concrete inner structs nor caller-held FlatTransaction maps are mutated
// by Autofill. Direct mutations to inner maps on the returned FlatTransaction do
// mutate FlatTransaction inners in place because FlatTransaction.Flatten aliases
// the caller's map.
func (b *Batch) Flatten() FlatTransaction {
	flattenedTx := b.BaseTx.Flatten()

	flattenedTx["TransactionType"] = b.TxType().String()

	rawTxs := make([]map[string]any, len(b.RawTransactions))
	for i := range b.RawTransactions {
		rawTxs[i] = b.RawTransactions[i].Flatten()
	}
	flattenedTx["RawTransactions"] = rawTxs

	if len(b.BatchSigners) > 0 {
		signers := make([]map[string]any, len(b.BatchSigners))
		for i := range b.BatchSigners {
			signers[i] = b.BatchSigners[i].Flatten()
		}
		flattenedTx["BatchSigners"] = signers
	}

	return flattenedTx
}

// Validate checks the base fields, inner count, each [RawTransaction] and
// any unsigned BatchSigner entries. Choose an execution mode before signing.
func (b *Batch) Validate() (bool, error) {
	if valid, err := b.BaseTx.Validate(); err != nil || !valid {
		return false, err
	}

	if count := len(b.RawTransactions); count < minBatchTransactionCount || count > maxBatchTransactionCount {
		return false, fmt.Errorf("%w: got %d", ErrBatchRawTransactionsCount, count)
	}

	for i := range b.RawTransactions {
		valid, err := b.RawTransactions[i].Validate()
		if err != nil {
			return false, fmt.Errorf("RawTransactions[%d]: %w", i, err)
		}
		if !valid {
			return false, fmt.Errorf("RawTransactions[%d]: %w", i, types.ErrBatchInnerTransactionInvalid)
		}
	}

	for i := range b.BatchSigners {
		if err := b.BatchSigners[i].Validate(); err != nil {
			return false, err
		}
	}

	return true, nil
}
