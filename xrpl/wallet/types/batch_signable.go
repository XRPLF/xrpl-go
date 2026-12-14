// Package types contains data structures for wallet operations and batch signing.
//
//revive:disable:var-naming
package types

import (
	"fmt"
	"slices"

	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/hash"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
)

// BatchSignable contains the fields used by a BatchV1_1 signature.
type BatchSignable struct {
	Account       string
	Sequence      uint32
	Flags         uint32
	TxIDs         []string
	BatchAccount  string
	SignerAccount string
}

// FromFlatBatchTransaction creates a BatchSignable from a Batch transaction.
// It returns an error if the transaction is invalid.
func FromFlatBatchTransaction(tx *transaction.FlatTransaction) (*BatchSignable, error) {
	account, ok := typecheck.ToString((*tx)["Account"])
	if !ok || account == "" {
		return nil, ErrAccountFieldIsNotAString
	}
	sequence, err := flatBatchSequenceValue(*tx)
	if err != nil {
		return nil, err
	}
	flags, ok := typecheck.ToUint32((*tx)["Flags"])
	if !ok {
		return nil, ErrFlagsFieldIsNotAnUint32
	}

	rawTxs, ok := (*tx)["RawTransactions"].([]map[string]any)
	if !ok {
		return nil, ErrRawTransactionsFieldIsNotAnArray
	}

	txIDs, err := hashBatchTxIDs(len(rawTxs), func(i int) (map[string]any, error) {
		innerRawTx, innerOK := rawTxs[i]["RawTransaction"].(map[string]any)
		if !innerOK {
			return nil, ErrRawTransactionFieldIsNotAnObject
		}
		return innerRawTx, nil
	})
	if err != nil {
		return nil, err
	}

	return &BatchSignable{
		Account:  account,
		Sequence: sequence,
		Flags:    flags,
		TxIDs:    txIDs,
	}, nil
}

// FromBatchTransaction creates a BatchSignable from a Batch transaction.
// It returns an error if the transaction is invalid.
func FromBatchTransaction(tx *transaction.Batch) (*BatchSignable, error) {
	if tx.Account == "" {
		return nil, ErrAccountFieldIsNotAString
	}
	sequence, err := batchSequenceValue(tx.Sequence, tx.TicketSequence)
	if err != nil {
		return nil, err
	}

	txIDs, err := hashBatchTxIDs(len(tx.RawTransactions), func(i int) (map[string]any, error) {
		innerRawTx, innerErr := tx.RawTransactions[i].Inner()
		if innerErr != nil {
			return nil, fmt.Errorf("%w: %w", ErrRawTransactionFieldIsNotAnObject, innerErr)
		}
		return innerRawTx, nil
	})
	if err != nil {
		return nil, err
	}

	return &BatchSignable{
		Account:  tx.Account.String(),
		Sequence: sequence,
		Flags:    tx.Flags,
		TxIDs:    txIDs,
	}, nil
}

func hashBatchTxIDs(count int, innerAt func(int) (map[string]any, error)) ([]string, error) {
	txIDs := make([]string, count)
	for i := range count {
		innerRawTx, err := innerAt(i)
		if err != nil {
			return nil, err
		}
		txID, err := hash.SignTx(innerRawTx)
		if err != nil {
			return nil, ErrFailedToGetTxIDFromRawTransaction{
				Err: err,
			}
		}
		txIDs[i] = txID
	}
	return txIDs, nil
}

func flatBatchSequenceValue(tx transaction.FlatTransaction) (uint32, error) {
	// An absent field is equivalent to its zero value, as in the struct-based
	// FromBatchTransaction path.
	var sequence uint32
	if value, exists := tx["Sequence"]; exists {
		var ok bool
		if sequence, ok = typecheck.ToUint32(value); !ok {
			return 0, ErrSequenceFieldIsNotAnUint32
		}
	}

	var ticketSequence uint32
	if value, exists := tx["TicketSequence"]; exists {
		var ok bool
		if ticketSequence, ok = typecheck.ToUint32(value); !ok {
			return 0, ErrTicketSequenceFieldIsNotAnUint32
		}
	}

	return batchSequenceValue(sequence, ticketSequence)
}

func batchSequenceValue(sequence, ticketSequence uint32) (uint32, error) {
	if sequence != 0 {
		if ticketSequence != 0 {
			return 0, ErrBatchSequenceAndTicket
		}
		return sequence, nil
	}
	if ticketSequence == 0 {
		return 0, ErrBatchSequenceNotSet
	}
	return ticketSequence, nil
}

// Equals reports whether two fragments bind the same common BatchV1_1 data.
func (b *BatchSignable) Equals(other *BatchSignable) bool {
	return b.Account == other.Account &&
		b.Sequence == other.Sequence &&
		b.Flags == other.Flags &&
		slices.Equal(b.TxIDs, other.TxIDs)
}

// Flatten returns the BatchSignable as a map[string]any for encoding.
func (b *BatchSignable) Flatten() map[string]any {
	flattened := map[string]any{
		"account":  b.Account,
		"sequence": b.Sequence,
		"flags":    b.Flags,
		"txIDs":    b.TxIDs,
	}
	if b.BatchAccount != "" {
		flattened["batchAccount"] = b.BatchAccount
	}
	if b.SignerAccount != "" {
		flattened["signerAccount"] = b.SignerAccount
	}
	return flattened
}
