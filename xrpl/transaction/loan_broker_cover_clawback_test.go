package transaction

import (
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoanBrokerCoverClawback_TxType(t *testing.T) {
	tx := &LoanBrokerCoverClawback{}
	assert.Equal(t, LoanBrokerCoverClawbackTx, tx.TxType())
}

func TestLoanBrokerCoverClawback_Flatten(t *testing.T) {
	id := types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430")

	testcases := []struct {
		name     string
		tx       *LoanBrokerCoverClawback
		expected FlatTransaction
	}{
		{
			name: "pass - empty",
			tx:   &LoanBrokerCoverClawback{},
			expected: FlatTransaction{
				"TransactionType": LoanBrokerCoverClawbackTx.String(),
			},
		},
		{
			name: "pass - complete",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:            "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					Fee:                1000000,
					Sequence:           1,
					LastLedgerSequence: 3000000,
				},
				LoanBrokerID: &id,
				Amount:       types.XRPCurrencyAmount(10000),
			},
			expected: FlatTransaction{
				"TransactionType":    LoanBrokerCoverClawbackTx.String(),
				"Account":            "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				"Fee":                "1000000",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(3000000),
				"LoanBrokerID":       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"Amount":             "10000",
			},
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			assert.Equal(t, testcase.expected, testcase.tx.Flatten())
		})
	}
}

func validLoanBrokerCoverClawback(mods ...func(*LoanBrokerCoverClawback)) *LoanBrokerCoverClawback {
	tx := &LoanBrokerCoverClawback{
		BaseTx: BaseTx{
			Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
			TransactionType: LoanBrokerCoverClawbackTx,
		},
		LoanBrokerID: new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430")),
		Amount: types.IssuedCurrencyAmount{
			Issuer:   types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"),
			Currency: "FOO",
			Value:    "0",
		},
	}
	for _, mod := range mods {
		mod(tx)
	}
	return tx
}

func TestLoanBrokerCoverClawback_Validate(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *LoanBrokerCoverClawback
		expected error
	}{
		{
			name:     "fail - base tx invalid",
			tx:       validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) { tx.Account = "" }),
			expected: ErrInvalidAccount,
		},
		{
			name: "fail - LoanBrokerID invalid",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.LoanBrokerID = new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F43"))
				tx.Amount = types.XRPCurrencyAmount(10000)
			}),
			expected: ErrLoanBrokerCoverClawbackLoanBrokerIDInvalid,
		},
		{
			name: "fail - both LoanBrokerID and Amount missing",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.LoanBrokerID = nil
				tx.Amount = nil
			}),
			expected: ErrLoanBrokerCoverClawbackLoanBrokerIDOrAmountRequired,
		},
		{
			name: "fail - LoanBrokerID empty string and Amount missing",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.LoanBrokerID = new(types.LoanBrokerID(""))
				tx.Amount = nil
			}),
			expected: ErrLoanBrokerCoverClawbackLoanBrokerIDOrAmountRequired,
		},
		{
			name: "fail - Amount is XRP",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.LoanBrokerID = nil
				tx.Amount = types.XRPCurrencyAmount(10000)
			}),
			expected: ErrLoanBrokerCoverClawbackAmountInvalidType,
		},
		{
			name: "fail - issued currency Amount negative",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.Amount = types.IssuedCurrencyAmount{
					Issuer:   types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"),
					Currency: "FOO",
					Value:    "-1",
				}
			}),
			expected: ErrLoanBrokerCoverClawbackAmountNegative,
		},
		{
			name: "fail - MPT Amount negative",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.Amount = types.MPTCurrencyAmount{
					MPTIssuanceID: "00002403C84A0A28E0190E208E982C352BBD5006600555CF",
					Value:         "-1",
				}
			}),
			expected: ErrLoanBrokerCoverClawbackAmountNegative,
		},
		{
			name:     "pass - complete",
			tx:       validLoanBrokerCoverClawback(),
			expected: nil,
		},
		{
			name:     "pass - with Amount only",
			tx:       validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) { tx.LoanBrokerID = nil }),
			expected: nil,
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			ok, err := testcase.tx.Validate()
			assert.Equal(t, ok, testcase.expected == nil)
			if testcase.expected != nil {
				require.ErrorIs(t, err, testcase.expected)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
