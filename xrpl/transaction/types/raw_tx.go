//revive:disable:var-naming
package types

import (
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
	"github.com/XRPLF/xrpl-go/xrpl/internal/txtype"
)

// RawTransaction represents the wrapper structure for a transaction within a Batch.
//
// The inner transaction Fee can be absent or the string "0". SigningPubKey
// must be present and must be an empty string. Signers and TxnSignature are
// forbidden on inner transactions. LastLedgerSequence is optional and, when
// present, must be a valid uint32.
type RawTransaction struct {
	RawTransaction map[string]any `json:"RawTransaction"`
}

// Flatten returns the flattened map representation of the RawTransaction.
func (r *RawTransaction) Flatten() map[string]any {
	return map[string]any{
		"RawTransaction": r.RawTransaction,
	}
}

// Validate validates the RawTransaction and its wrapped transaction.
func (r *RawTransaction) Validate() (bool, error) {
	// Validate RawTransaction field exists
	if r.RawTransaction == nil {
		return false, ErrBatchRawTransactionMissing
	}

	return validateRawTransaction(r.RawTransaction)
}

func validateRawTransaction(rawTx map[string]any) (bool, error) {
	// Check that TransactionType is not "Batch" (no nesting)
	if txType, ok := typecheck.ToString(rawTx["TransactionType"]); ok && txType == "Batch" {
		return false, ErrBatchNestedTransaction
	}

	// Reject consensus-generated pseudo-transactions inside Batch.
	if _, ok := txtype.PseudoName(rawTx["TransactionType"]); ok {
		return false, ErrBatchPseudoTransaction
	}

	// Check for the TfInnerBatchTxn flag in the inner transactions
	if flags, ok := typecheck.ToUint32(rawTx["Flags"]); !ok || !flag.Contains(flags, TfInnerBatchTxn) {
		return false, ErrBatchMissingInnerFlag
	}

	// Fee must be "0" for inner transactions (or missing, which means 0)
	if feeField, exists := rawTx["Fee"]; exists {
		if feeStr, ok := feeField.(string); !ok || feeStr != "0" {
			return false, ErrBatchInnerTransactionInvalid
		}
	}

	// SigningPubKey must be explicitly present and empty for inner transactions.
	// An absent key yields nil, which fails the string assertion.
	if signingPubKey, ok := rawTx["SigningPubKey"].(string); !ok || signingPubKey != "" {
		return false, ErrBatchInnerTransactionInvalid
	}

	// LastLedgerSequence is optional on inner transactions, matching xrpld.
	if lastLedgerSequence, exists := rawTx["LastLedgerSequence"]; exists {
		if _, ok := typecheck.ToUint32(lastLedgerSequence); !ok {
			return false, ErrBatchInnerTransactionInvalid
		}
	}

	// Check for disallowed fields in inner transactions
	if _, exists := rawTx["Signers"]; exists {
		return false, ErrBatchInnerTransactionInvalid
	}
	if _, exists := rawTx["TxnSignature"]; exists {
		return false, ErrBatchInnerTransactionInvalid
	}

	return true, nil
}
