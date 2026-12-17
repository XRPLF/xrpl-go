package transaction_test

import (
	"encoding/json"
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

func ExampleRawTransaction_Inner() {
	// A typed pointer lets the wrapper check both the Payment and the Batch rules.
	inner := transaction.RawTransaction{RawTransaction: &transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account:         "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			TransactionType: transaction.PaymentTx,
			Flags:           types.TfInnerBatchTxn,
		},
		Destination: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		Amount:      types.XRPCurrencyAmount(6_000_000),
	}}
	if _, err := inner.Validate(); err != nil {
		fmt.Println(err)
		return
	}
	fields, err := inner.Inner()
	if err != nil {
		fmt.Println(err)
		return
	}
	// The outer Batch pays the fee and carries the signatures.
	fmt.Printf("%s: Fee=%q SigningPubKey=%q\n", fields.TxType(), fields["Fee"], fields["SigningPubKey"])
	// Output:
	// Payment: Fee="0" SigningPubKey=""
}

func ExampleGetBalanceChanges() {
	// This excerpt shows only the affected account. Ledger balances are in drops.
	const data = `{
		"TransactionResult": "tesSUCCESS",
		"AffectedNodes": [{"ModifiedNode": {
			"LedgerEntryType": "AccountRoot",
			"PreviousFields": {"Balance": "10000000000"},
			"FinalFields": {"Account": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", "Balance": "20000000009"}
		}}]
	}`
	var metadata transaction.TxMetadataBuilder
	if err := json.Unmarshal([]byte(data), &metadata); err != nil {
		fmt.Println(err)
		return
	}

	meta := metadata.AsTxObjMeta()
	changes, err := transaction.GetBalanceChanges(&meta)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, change := range changes {
		for _, balance := range change.Balances {
			fmt.Println(change.Account, balance.Value, balance.Currency)
		}
	}
	// Output:
	// r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59 10000.000009 XRP
}
