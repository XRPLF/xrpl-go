package transaction

import (
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoanSet_TxType(t *testing.T) {
	tx := &LoanSet{}
	assert.Equal(t, LoanSetTx, tx.TxType())
}

func TestLoanSet_Flatten(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *LoanSet
		expected FlatTransaction
	}{
		{
			name: "pass - empty",
			tx:   &LoanSet{},
			expected: FlatTransaction{
				"TransactionType":    LoanSetTx.String(),
				"LoanBrokerID":       "",
				"PrincipalRequested": "",
			},
		},
		{
			name: "pass - complete",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:            "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					Fee:                1000000,
					Sequence:           1,
					LastLedgerSequence: 3000000,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				Counterparty:       new(types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds")),
				InterestRate:       new(types.InterestRate(5000)),
				PaymentInterval:    new(types.PaymentInterval(2592000)),
			},
			expected: FlatTransaction{
				"TransactionType":    LoanSetTx.String(),
				"Account":            "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
				"Fee":                "1000000",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(3000000),
				"LoanBrokerID":       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"PrincipalRequested": "100000",
				"Counterparty":       "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				"InterestRate":       uint32(5000),
				"PaymentInterval":    uint32(2592000),
			},
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			assert.Equal(t, testcase.expected, testcase.tx.Flatten())
		})
	}
}

func validLoanSet(mods ...func(*LoanSet)) *LoanSet {
	tx := &LoanSet{
		BaseTx: BaseTx{
			Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
			TransactionType: LoanSetTx,
		},
		LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
		PrincipalRequested: types.XRPLNumber("100000"),
	}
	for _, mod := range mods {
		mod(tx)
	}
	return tx
}

func TestLoanSet_Validate(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *LoanSet
		expected error
	}{
		{
			name:     "fail - base tx invalid",
			tx:       validLoanSet(func(tx *LoanSet) { tx.Account = "" }),
			expected: ErrInvalidAccount,
		},
		{
			name:     "fail - LoanBrokerID required",
			tx:       validLoanSet(func(tx *LoanSet) { tx.LoanBrokerID = "" }),
			expected: ErrLoanSetLoanBrokerIDRequired,
		},
		{
			name:     "fail - PrincipalRequested required",
			tx:       validLoanSet(func(tx *LoanSet) { tx.PrincipalRequested = "" }),
			expected: ErrLoanSetPrincipalRequestedRequired,
		},
		{
			name: "fail - LoanBrokerID invalid",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.LoanBrokerID = "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F43"
			}),
			expected: ErrLoanSetLoanBrokerIDInvalid,
		},
		{
			name:     "fail - PrincipalRequested invalid",
			tx:       validLoanSet(func(tx *LoanSet) { tx.PrincipalRequested = types.XRPLNumber("invalid") }),
			expected: ErrLoanSetPrincipalRequestedInvalid,
		},
		{
			name:     "fail - Data too long",
			tx:       validLoanSet(func(tx *LoanSet) { tx.Data = new(types.Data("A" + strings.Repeat("B", 512))) }),
			expected: ErrLoanSetDataInvalid,
		},
		{
			name:     "fail - OverpaymentFee too high",
			tx:       validLoanSet(func(tx *LoanSet) { tx.OverpaymentFee = new(uint32(100001)) }),
			expected: ErrLoanSetOverpaymentFeeInvalid,
		},
		{
			name:     "fail - Counterparty invalid",
			tx:       validLoanSet(func(tx *LoanSet) { tx.Counterparty = new(types.Address("invalid")) }),
			expected: ErrLoanSetCounterpartyInvalid,
		},
		{
			name:     "fail - PaymentInterval too low",
			tx:       validLoanSet(func(tx *LoanSet) { tx.PaymentInterval = new(types.PaymentInterval(59)) }),
			expected: ErrLoanSetPaymentIntervalInvalid,
		},
		{
			name:     "fail - InterestRate too high",
			tx:       validLoanSet(func(tx *LoanSet) { tx.InterestRate = new(types.InterestRate(100001)) }),
			expected: ErrLoanSetInterestRateInvalid,
		},
		{
			name:     "fail - LateInterestRate too high",
			tx:       validLoanSet(func(tx *LoanSet) { tx.LateInterestRate = new(types.InterestRate(100001)) }),
			expected: ErrLoanSetLateInterestRateInvalid,
		},
		{
			name:     "fail - CloseInterestRate too high",
			tx:       validLoanSet(func(tx *LoanSet) { tx.CloseInterestRate = new(types.InterestRate(100001)) }),
			expected: ErrLoanSetCloseInterestRateInvalid,
		},
		{
			name:     "fail - OverpaymentInterestRate too high",
			tx:       validLoanSet(func(tx *LoanSet) { tx.OverpaymentInterestRate = new(types.InterestRate(100001)) }),
			expected: ErrLoanSetOverpaymentInterestRateInvalid,
		},
		{
			name: "fail - GracePeriod longer than PaymentInterval",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.PaymentInterval = new(types.PaymentInterval(60))
				tx.GracePeriod = new(types.GracePeriod(61))
			}),
			expected: ErrLoanSetGracePeriodInvalid,
		},
		{
			name:     "fail - LoanOriginationFee invalid",
			tx:       validLoanSet(func(tx *LoanSet) { tx.LoanOriginationFee = new(types.XRPLNumber("invalid")) }),
			expected: ErrLoanSetLoanOriginationFeeInvalid,
		},
		{
			name:     "fail - LoanServiceFee invalid",
			tx:       validLoanSet(func(tx *LoanSet) { tx.LoanServiceFee = new(types.XRPLNumber("invalid")) }),
			expected: ErrLoanSetLoanServiceFeeInvalid,
		},
		{
			name:     "fail - LatePaymentFee invalid",
			tx:       validLoanSet(func(tx *LoanSet) { tx.LatePaymentFee = new(types.XRPLNumber("invalid")) }),
			expected: ErrLoanSetLatePaymentFeeInvalid,
		},
		{
			name:     "fail - ClosePaymentFee invalid",
			tx:       validLoanSet(func(tx *LoanSet) { tx.ClosePaymentFee = new(types.XRPLNumber("invalid")) }),
			expected: ErrLoanSetClosePaymentFeeInvalid,
		},
		{
			name: "pass - interest rates at maximum",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.InterestRate = new(types.InterestRate(100000))
				tx.LateInterestRate = new(types.InterestRate(100000))
				tx.CloseInterestRate = new(types.InterestRate(100000))
				tx.OverpaymentInterestRate = new(types.InterestRate(100000))
			}),
			expected: nil,
		},
		{
			name: "pass - complete",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.InterestRate = new(types.InterestRate(5000))
				tx.PaymentInterval = new(types.PaymentInterval(2592000))
			}),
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

func TestLoanSet_Flags(t *testing.T) {
	tests := []struct {
		name     string
		setter   func(*LoanSet)
		expected uint32
	}{
		{
			name: "pass - SetLoanOverpaymentFlag",
			setter: func(ls *LoanSet) {
				ls.SetLoanOverpaymentFlag()
			},
			expected: TfLoanOverpayment,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ls := &LoanSet{}
			tt.setter(ls)
			if ls.Flags != tt.expected {
				t.Errorf("Expected LoanSet Flags to be %d, got %d", tt.expected, ls.Flags)
			}
		})
	}
}
