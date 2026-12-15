package transaction

import (
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoanBrokerCoverWithdraw_TxType(t *testing.T) {
	tx := &LoanBrokerCoverWithdraw{}
	assert.Equal(t, LoanBrokerCoverWithdrawTx, tx.TxType())
}

func TestLoanBrokerCoverWithdraw_Flatten(t *testing.T) {
	destTag := uint32(42)

	testcases := []struct {
		name     string
		tx       *LoanBrokerCoverWithdraw
		expected FlatTransaction
	}{
		{
			name: "pass - empty",
			tx:   &LoanBrokerCoverWithdraw{},
			expected: FlatTransaction{
				"TransactionType": LoanBrokerCoverWithdrawTx.String(),
				"LoanBrokerID":    "",
			},
		},
		{
			name: "pass - complete",
			tx: &LoanBrokerCoverWithdraw{
				BaseTx: BaseTx{
					Account:            "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					Fee:                1000000,
					Sequence:           1,
					LastLedgerSequence: 3000000,
				},
				LoanBrokerID: "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Amount:       types.XRPCurrencyAmount(10000),
			},
			expected: FlatTransaction{
				"TransactionType":    LoanBrokerCoverWithdrawTx.String(),
				"Account":            "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				"Fee":                "1000000",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(3000000),
				"LoanBrokerID":       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"Amount":             "10000",
			},
		},
		{
			name: "pass - with Destination",
			tx: &LoanBrokerCoverWithdraw{
				BaseTx: BaseTx{
					Account:            "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					Fee:                1000000,
					Sequence:           1,
					LastLedgerSequence: 3000000,
				},
				LoanBrokerID:   "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Amount:         types.XRPCurrencyAmount(10000),
				Destination:    new(types.Address("rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5")),
				DestinationTag: &destTag,
			},
			expected: FlatTransaction{
				"TransactionType":    LoanBrokerCoverWithdrawTx.String(),
				"Account":            "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				"Fee":                "1000000",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(3000000),
				"LoanBrokerID":       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"Amount":             "10000",
				"Destination":        "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
				"DestinationTag":     uint32(42),
			},
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			assert.Equal(t, testcase.expected, testcase.tx.Flatten())
		})
	}
}

func validLoanBrokerCoverWithdraw(mods ...func(*LoanBrokerCoverWithdraw)) *LoanBrokerCoverWithdraw {
	tx := &LoanBrokerCoverWithdraw{
		BaseTx: BaseTx{
			Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
			TransactionType: LoanBrokerCoverWithdrawTx,
		},
		LoanBrokerID: "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
		Amount:       types.XRPCurrencyAmount(10000),
	}
	for _, mod := range mods {
		mod(tx)
	}
	return tx
}

func TestLoanBrokerCoverWithdraw_Validate(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *LoanBrokerCoverWithdraw
		expected error
	}{
		{
			name:     "fail - base tx invalid",
			tx:       validLoanBrokerCoverWithdraw(func(tx *LoanBrokerCoverWithdraw) { tx.Account = "" }),
			expected: ErrInvalidAccount,
		},
		{
			name:     "fail - LoanBrokerID required",
			tx:       validLoanBrokerCoverWithdraw(func(tx *LoanBrokerCoverWithdraw) { tx.LoanBrokerID = "" }),
			expected: ErrLoanBrokerCoverWithdrawLoanBrokerIDRequired,
		},
		{
			name:     "fail - Amount required",
			tx:       validLoanBrokerCoverWithdraw(func(tx *LoanBrokerCoverWithdraw) { tx.Amount = nil }),
			expected: ErrLoanBrokerCoverWithdrawAmountRequired,
		},
		{
			name: "fail - LoanBrokerID invalid",
			tx: validLoanBrokerCoverWithdraw(func(tx *LoanBrokerCoverWithdraw) {
				tx.LoanBrokerID = "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F43"
			}),
			expected: ErrLoanBrokerCoverWithdrawLoanBrokerIDInvalid,
		},
		{
			name: "fail - Amount invalid",
			tx: validLoanBrokerCoverWithdraw(func(tx *LoanBrokerCoverWithdraw) {
				tx.Amount = types.IssuedCurrencyAmount{
					Issuer:   types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"),
					Currency: "FOO",
					Value:    "-1",
				}
			}),
			expected: ErrInvalidTokenValue,
		},
		{
			name: "fail - Destination invalid",
			tx: validLoanBrokerCoverWithdraw(func(tx *LoanBrokerCoverWithdraw) {
				tx.Destination = new(types.Address("invalid"))
			}),
			expected: ErrInvalidDestination,
		},
		{
			name:     "pass - complete",
			tx:       validLoanBrokerCoverWithdraw(),
			expected: nil,
		},
		{
			name: "pass - with Destination and DestinationTag",
			tx: validLoanBrokerCoverWithdraw(func(tx *LoanBrokerCoverWithdraw) {
				tx.Destination = new(types.Address("rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5"))
				tx.DestinationTag = new(uint32(42))
			}),
			expected: nil,
		},
		{
			name: "fail - zero LoanBrokerID",
			tx: &LoanBrokerCoverWithdraw{
				BaseTx:       BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerCoverWithdrawTx},
				LoanBrokerID: strings.Repeat("0", 64),
				Amount:       types.XRPCurrencyAmount(10000),
			},
			expected: ErrLoanBrokerCoverWithdrawLoanBrokerIDInvalid,
		},
		{
			name: "fail - Amount zero XRP",
			tx: &LoanBrokerCoverWithdraw{
				BaseTx:       BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerCoverWithdrawTx},
				LoanBrokerID: "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Amount:       types.XRPCurrencyAmount(0),
			},
			expected: ErrLoanBrokerCoverWithdrawAmountZero,
		},
		{
			name: "fail - Amount zero IOU",
			tx: &LoanBrokerCoverWithdraw{
				BaseTx:       BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerCoverWithdrawTx},
				LoanBrokerID: "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Amount:       types.IssuedCurrencyAmount{Currency: "USD", Issuer: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", Value: "0"},
			},
			expected: ErrLoanBrokerCoverWithdrawAmountZero,
		},
		{
			name: "fail - Amount zero IOU with huge exponent",
			tx: &LoanBrokerCoverWithdraw{
				BaseTx:       BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerCoverWithdrawTx},
				LoanBrokerID: "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Amount:       types.IssuedCurrencyAmount{Currency: "USD", Issuer: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", Value: "0e999999999999999999999"},
			},
			expected: ErrLoanBrokerCoverWithdrawAmountZero,
		},
		{
			name: "fail - Amount zero MPT",
			tx: &LoanBrokerCoverWithdraw{
				BaseTx:       BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerCoverWithdrawTx},
				LoanBrokerID: "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Amount:       types.MPTCurrencyAmount{MPTIssuanceID: "000004C463C52827307480341125DA0577DEFC38405B0E3E", Value: "0"},
			},
			expected: ErrLoanBrokerCoverWithdrawAmountZero,
		},
		{
			name: "fail - Destination ACCOUNT_ZERO",
			tx: &LoanBrokerCoverWithdraw{
				BaseTx:       BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerCoverWithdrawTx},
				LoanBrokerID: "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Amount:       types.XRPCurrencyAmount(10000),
				Destination:  new(types.Address("rrrrrrrrrrrrrrrrrrrrrhoLvTp")),
			},
			expected: ErrDestinationZero,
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
