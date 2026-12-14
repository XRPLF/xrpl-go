package ledger

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestLoanBroker(t *testing.T) {
	ownerCount := types.OwnerCount(5)
	debtTotal := types.XRPLNumber("500000")
	coverAvailable := types.XRPLNumber("100000")
	coverRateMinimum := types.CoverRate(5000)
	coverRateLiquidation := types.CoverRate(1000)
	managementFeeRate := uint16(100)

	tests := []struct {
		name       string
		loanBroker Object
		expected   string
	}{
		{
			name: "pass - standard loan broker",
			loanBroker: &LoanBroker{
				LedgerEntryType:   LoanBrokerEntry,
				Flags:             0,
				Sequence:          3606,
				LoanSequence:      1,
				OwnerNode:         "0000000000000000",
				VaultNode:         "0000000000000000",
				VaultID:           "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Account:           "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
				Owner:             "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				DebtMaximum:       types.XRPLNumber("1000000"),
				PreviousTxnID:     "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
				PreviousTxnLgrSeq: 28991004,
			},
			expected: `{
	"LedgerEntryType": "LoanBroker",
	"Flags": 0,
	"Sequence": 3606,
	"LoanSequence": 1,
	"OwnerNode": "0000000000000000",
	"VaultNode": "0000000000000000",
	"VaultID": "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
	"Account": "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
	"Owner": "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
	"DebtMaximum": "1000000",
	"PreviousTxnID": "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
	"PreviousTxnLgrSeq": 28991004
}`,
		},
		{
			name: "pass - with optional fields",
			loanBroker: &LoanBroker{
				LedgerEntryType:      LoanBrokerEntry,
				Flags:                LsfLoanBrokerPrivate,
				Sequence:             3606,
				LoanSequence:         1,
				OwnerNode:            "0000000000000000",
				VaultNode:            "0000000000000000",
				VaultID:              "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Account:              "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
				Owner:                "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				OwnerCount:           &ownerCount,
				Data:                 "DEADBEEF",
				ManagementFeeRate:    &managementFeeRate,
				DebtTotal:            &debtTotal,
				DebtMaximum:          types.XRPLNumber("1000000"),
				CoverAvailable:       &coverAvailable,
				CoverRateMinimum:     &coverRateMinimum,
				CoverRateLiquidation: &coverRateLiquidation,
				DomainID:             "A91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PreviousTxnID:        "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
				PreviousTxnLgrSeq:    28991004,
			},
			expected: `{
	"LedgerEntryType": "LoanBroker",
	"Flags": 65536,
	"Sequence": 3606,
	"LoanSequence": 1,
	"OwnerNode": "0000000000000000",
	"VaultNode": "0000000000000000",
	"VaultID": "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
	"Account": "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
	"Owner": "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
	"OwnerCount": 5,
	"Data": "DEADBEEF",
	"ManagementFeeRate": 100,
	"DebtTotal": "500000",
	"DebtMaximum": "1000000",
	"CoverAvailable": "100000",
	"CoverRateMinimum": 5000,
	"CoverRateLiquidation": 1000,
	"DomainID": "A91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
	"PreviousTxnID": "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
	"PreviousTxnLgrSeq": 28991004
}`,
		},
		{
			// A DebtMaximum of 0 (no limit) is omitted on the ledger.
			name: "pass - omits default zero DebtMaximum",
			loanBroker: &LoanBroker{
				LedgerEntryType:   LoanBrokerEntry,
				Flags:             0,
				Sequence:          3606,
				LoanSequence:      1,
				OwnerNode:         "0000000000000000",
				VaultNode:         "0000000000000000",
				VaultID:           "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Account:           "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
				Owner:             "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				PreviousTxnID:     "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
				PreviousTxnLgrSeq: 28991004,
			},
			expected: `{
	"LedgerEntryType": "LoanBroker",
	"Flags": 0,
	"Sequence": 3606,
	"LoanSequence": 1,
	"OwnerNode": "0000000000000000",
	"VaultNode": "0000000000000000",
	"VaultID": "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
	"Account": "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
	"Owner": "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
	"PreviousTxnID": "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
	"PreviousTxnLgrSeq": 28991004
}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := testutil.SerializeAndDeserialize(t, test.loanBroker, test.expected); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestLoanBroker_EntryType(t *testing.T) {
	s := &LoanBroker{}
	require.Equal(t, LoanBrokerEntry, s.EntryType())
}

func TestLoanBroker_SetLsfLoanBrokerPrivate(t *testing.T) {
	s := &LoanBroker{}
	s.SetLsfLoanBrokerPrivate()
	require.Equal(t, LsfLoanBrokerPrivate, s.Flags)
}
