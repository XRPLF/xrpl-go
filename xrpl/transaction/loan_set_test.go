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
				Counterparty:       func() *types.Address { v := types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"); return &v }(),
				InterestRate:       func() *types.InterestRate { v := types.InterestRate(5000); return &v }(),
				PaymentInterval:    func() *types.PaymentInterval { v := types.PaymentInterval(2592000); return &v }(),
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
		{
			name: "pass - explicit zero PaymentInterval and GracePeriod",
			tx: &LoanSet{
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				PaymentInterval:    new(types.PaymentInterval(0)),
				GracePeriod:        new(types.GracePeriod(0)),
			},
			expected: FlatTransaction{
				"TransactionType":    LoanSetTx.String(),
				"LoanBrokerID":       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"PrincipalRequested": "100000",
				"PaymentInterval":    uint32(0),
				"GracePeriod":        uint32(0),
			},
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			assert.Equal(t, testcase.expected, testcase.tx.Flatten())
		})
	}
}

func TestLoanSet_Validate(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *LoanSet
		expected error
	}{
		{
			name: "fail - base tx invalid",
			tx: &LoanSet{
				BaseTx: BaseTx{
					TransactionType: LoanSetTx,
				},
			},
			expected: ErrInvalidAccount,
		},
		{
			name: "fail - LoanBrokerID required",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				PrincipalRequested: types.XRPLNumber("100000"),
			},
			expected: ErrLoanSetLoanBrokerIDRequired,
		},
		{
			name: "fail - PrincipalRequested required",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID: "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
			},
			expected: ErrLoanSetPrincipalRequestedRequired,
		},
		{
			name: "fail - LoanBrokerID invalid",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F43",
				PrincipalRequested: types.XRPLNumber("100000"),
			},
			expected: ErrLoanSetLoanBrokerIDInvalid,
		},
		{
			name: "fail - PrincipalRequested invalid",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("invalid"),
			},
			expected: ErrLoanSetPrincipalRequestedInvalid,
		},
		{
			name: "fail - Data too long",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				Data:               func() *types.Data { v := types.Data("A" + strings.Repeat("B", 512)); return &v }(),
			},
			expected: ErrLoanSetDataInvalid,
		},
		{
			name: "fail - OverpaymentFee too high",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				OverpaymentFee:     func() *uint32 { v := uint32(100001); return &v }(),
			},
			expected: ErrLoanSetOverpaymentFeeInvalid,
		},
		{
			name: "pass - complete",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				InterestRate:       func() *types.InterestRate { v := types.InterestRate(5000); return &v }(),
				PaymentInterval:    func() *types.PaymentInterval { v := types.PaymentInterval(2592000); return &v }(),
			},
			expected: nil,
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			ok, err := testcase.tx.Validate()
			require.Equal(t, testcase.expected == nil, ok)
			require.ErrorIs(t, err, testcase.expected)
		})
	}
}

func TestLoanSet_ValidatePaymentSchedule(t *testing.T) {
	tests := []struct {
		name            string
		paymentInterval *types.PaymentInterval
		gracePeriod     *types.GracePeriod
		wantErr         error
	}{
		{name: "both omitted"},
		{name: "PaymentInterval zero", paymentInterval: new(types.PaymentInterval(0)), wantErr: ErrLoanSetPaymentIntervalInvalid},
		{name: "PaymentInterval 59", paymentInterval: new(types.PaymentInterval(59)), wantErr: ErrLoanSetPaymentIntervalInvalid},
		{name: "PaymentInterval 60", paymentInterval: new(types.PaymentInterval(60))},
		{name: "PaymentInterval zero with valid GracePeriod", paymentInterval: new(types.PaymentInterval(0)), gracePeriod: new(types.GracePeriod(60)), wantErr: ErrLoanSetPaymentIntervalInvalid},
		{name: "GracePeriod zero without PaymentInterval", gracePeriod: new(types.GracePeriod(0)), wantErr: ErrLoanSetGracePeriodInvalid},
		{name: "GracePeriod 59 without PaymentInterval", gracePeriod: new(types.GracePeriod(59)), wantErr: ErrLoanSetGracePeriodInvalid},
		{name: "GracePeriod 60 without PaymentInterval", gracePeriod: new(types.GracePeriod(60))},
		{name: "GracePeriod 61 without PaymentInterval", gracePeriod: new(types.GracePeriod(61)), wantErr: ErrLoanSetGracePeriodInvalid},
		{name: "GracePeriod zero with PaymentInterval", paymentInterval: new(types.PaymentInterval(120)), gracePeriod: new(types.GracePeriod(0)), wantErr: ErrLoanSetGracePeriodInvalid},
		{name: "GracePeriod 59 with PaymentInterval", paymentInterval: new(types.PaymentInterval(120)), gracePeriod: new(types.GracePeriod(59)), wantErr: ErrLoanSetGracePeriodInvalid},
		{name: "GracePeriod 60 with PaymentInterval", paymentInterval: new(types.PaymentInterval(120)), gracePeriod: new(types.GracePeriod(60))},
		{name: "GracePeriod equal to 61s PaymentInterval", paymentInterval: new(types.PaymentInterval(61)), gracePeriod: new(types.GracePeriod(61))},
		{name: "GracePeriod equal to PaymentInterval", paymentInterval: new(types.PaymentInterval(120)), gracePeriod: new(types.GracePeriod(120))},
		{name: "GracePeriod above PaymentInterval", paymentInterval: new(types.PaymentInterval(120)), gracePeriod: new(types.GracePeriod(121)), wantErr: ErrLoanSetGracePeriodInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: "100000",
				PaymentInterval:    tt.paymentInterval,
				GracePeriod:        tt.gracePeriod,
			}
			ok, err := tx.Validate()
			require.Equal(t, tt.wantErr == nil, ok)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestLoanSet_ValidateInnerBatchCounterparty(t *testing.T) {
	tests := []struct {
		name         string
		flags        uint32
		counterparty *types.Address
		wantErr      error
	}{
		{name: "inner Batch without Counterparty", flags: types.TfInnerBatchTxn, wantErr: ErrLoanSetInnerBatchCounterpartyRequired},
		{name: "inner Batch with combined flags and no Counterparty", flags: types.TfInnerBatchTxn | TfLoanOverpayment, wantErr: ErrLoanSetInnerBatchCounterpartyRequired},
		{name: "inner Batch with empty Counterparty", flags: types.TfInnerBatchTxn, counterparty: new(types.Address("")), wantErr: ErrInvalidAccount},
		{name: "inner Batch with invalid Counterparty", flags: types.TfInnerBatchTxn, counterparty: new(types.Address("invalid")), wantErr: ErrInvalidAccount},
		{name: "inner Batch with valid Counterparty", flags: types.TfInnerBatchTxn | TfLoanOverpayment, counterparty: new(types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
					Flags:           tt.flags,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: "100000",
				Counterparty:       tt.counterparty,
			}
			ok, err := tx.Validate()
			require.Equal(t, tt.wantErr == nil, ok)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestLoanSet_ValidateInterestRateBounds(t *testing.T) {
	maxRate := types.InterestRate(100_000)
	aboveMax := maxRate + 1
	tests := []struct {
		name                                   string
		interest, late, closeRate, overpayment *types.InterestRate
		wantErr                                error
	}{
		{name: "all rates at maximum", interest: &maxRate, late: &maxRate, closeRate: &maxRate, overpayment: &maxRate},
		{name: "interest above maximum", interest: &aboveMax, wantErr: ErrLoanSetInterestRateInvalid},
		{name: "late interest above maximum", late: &aboveMax, wantErr: ErrLoanSetLateInterestRateInvalid},
		{name: "close interest above maximum", closeRate: &aboveMax, wantErr: ErrLoanSetCloseInterestRateInvalid},
		{name: "overpayment interest above maximum", overpayment: &aboveMax, wantErr: ErrLoanSetOverpaymentInterestRateInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID:            "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested:      "100000",
				InterestRate:            tt.interest,
				LateInterestRate:        tt.late,
				CloseInterestRate:       tt.closeRate,
				OverpaymentInterestRate: tt.overpayment,
			}
			ok, err := tx.Validate()
			require.Equal(t, tt.wantErr == nil, ok)
			require.ErrorIs(t, err, tt.wantErr)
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
