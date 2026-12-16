package account

import (
	"encoding/json"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestNoRippleCheckRequest(t *testing.T) {
	s := NoRippleCheckRequest{
		Account:      types.Address("r9cZA1mLK5R5Am25ArfXF7tRp1PeperEvH"),
		Role:         "gateway",
		Transactions: true,
		Limit:        10,
		LedgerHash:   common.LedgerHash("0000000000000000000000000000000000000000000000000000000000000000"),
		LedgerIndex:  common.Validated,
	}

	j := `{
	"account": "r9cZA1mLK5R5Am25ArfXF7tRp1PeperEvH",
	"role": "gateway",
	"transactions": true,
	"limit": 10,
	"ledger_hash": "0000000000000000000000000000000000000000000000000000000000000000",
	"ledger_index": "validated"
}`
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestNoRippleCheckResponse(t *testing.T) {
	s := NoRippleCheckResponse{
		LedgerCurrentIndex: common.LedgerIndex(1234567890),
		Problems:           []string{"problem1", "problem2"},
		Transactions: []transaction.FlatTransaction{
			{
				"Account":         "r9cZA1mLK5R5Am25ArfXF7tRp1PeperEvH",
				"Fee":             "1000000000",
				"Sequence":        1,
				"TransactionType": "Payment",
				"Amount":          "1000000000",
			},
		},
	}

	j := `{
	"ledger_current_index": 1234567890,
	"problems": [
		"problem1",
		"problem2"
	],
	"transactions": [
		{
			"Account": "r9cZA1mLK5R5Am25ArfXF7tRp1PeperEvH",
			"Amount": "1000000000",
			"Fee": "1000000000",
			"Sequence": 1,
			"TransactionType": "Payment"
		}
	],
	"validated": false
}`
	if err := testutil.Serialize(t, s, j); err != nil {
		t.Error(err)
	}

	// Omitted transactions stays omitted; explicit empty [] is preserved.
	omitted, err := json.Marshal(NoRippleCheckResponse{Problems: []string{}})
	require.NoError(t, err)
	require.NotContains(t, string(omitted), `"transactions"`)

	empty, err := json.Marshal(NoRippleCheckResponse{Problems: []string{}, Transactions: []transaction.FlatTransaction{}})
	require.NoError(t, err)
	require.Contains(t, string(empty), `"transactions":[]`)
}
