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
			name: "pass - preserves explicit zero and empty pointer fields",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
				},
				LoanBrokerID:            "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested:      types.XRPLNumber("100000"),
				Data:                    new(types.Data("")),
				LoanOriginationFee:      new(types.XRPLNumber("0")),
				LoanServiceFee:          new(types.XRPLNumber("0")),
				LatePaymentFee:          new(types.XRPLNumber("0")),
				ClosePaymentFee:         new(types.XRPLNumber("0")),
				OverpaymentFee:          new(uint32(0)),
				InterestRate:            new(types.InterestRate(0)),
				LateInterestRate:        new(types.InterestRate(0)),
				CloseInterestRate:       new(types.InterestRate(0)),
				OverpaymentInterestRate: new(types.InterestRate(0)),
				PaymentTotal:            new(types.PaymentTotal(0)),
				PaymentInterval:         new(types.PaymentInterval(0)),
				GracePeriod:             new(types.GracePeriod(0)),
			},
			expected: FlatTransaction{
				"TransactionType":         LoanSetTx.String(),
				"Account":                 "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
				"LoanBrokerID":            "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"PrincipalRequested":      "100000",
				"Data":                    "",
				"LoanOriginationFee":      "0",
				"LoanServiceFee":          "0",
				"LatePaymentFee":          "0",
				"ClosePaymentFee":         "0",
				"OverpaymentFee":          uint32(0),
				"InterestRate":            uint32(0),
				"LateInterestRate":        uint32(0),
				"CloseInterestRate":       uint32(0),
				"OverpaymentInterestRate": uint32(0),
				"PaymentTotal":            uint32(0),
				"PaymentInterval":         uint32(0),
				"GracePeriod":             uint32(0),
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
			name: "fail - PaymentInterval too low",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				PaymentInterval:    func() *types.PaymentInterval { v := types.PaymentInterval(59); return &v }(),
			},
			expected: ErrLoanSetPaymentIntervalInvalid,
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
		{
			name: "fail - zero LoanBrokerID",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       strings.Repeat("0", 64),
				PrincipalRequested: types.XRPLNumber("100000"),
			},
			expected: ErrLoanSetLoanBrokerIDInvalid,
		},
		{
			name: "fail - PrincipalRequested zero",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("0"),
			},
			expected: ErrLoanSetPrincipalRequestedNotPositive,
		},
		{
			name: "fail - PrincipalRequested negative",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("-1"),
			},
			expected: ErrLoanSetPrincipalRequestedNotPositive,
		},
		{
			name: "pass - LoanOriginationFee zero and equal to PrincipalRequested in scientific notation",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("1e5"),
				LoanOriginationFee: new(types.XRPLNumber("100000")),
			},
			expected: nil,
		},
		{
			name: "fail - LoanOriginationFee negative",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				LoanOriginationFee: new(types.XRPLNumber("-1")),
			},
			expected: ErrLoanSetLoanOriginationFeeOutOfRange,
		},
		{
			name: "fail - LoanOriginationFee exceeds PrincipalRequested",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("1000000000000000000"),
				LoanOriginationFee: new(types.XRPLNumber("1000000000000000001")),
			},
			expected: ErrLoanSetLoanOriginationFeeOutOfRange,
		},
		{
			name: "fail - LoanOriginationFee explicit empty string",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				LoanOriginationFee: new(types.XRPLNumber("")),
			},
			expected: ErrLoanSetLoanOriginationFeeInvalid,
		},
		{
			name: "pass - zero fee fields",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				LoanOriginationFee: new(types.XRPLNumber("0")),
				LoanServiceFee:     new(types.XRPLNumber("0")),
				LatePaymentFee:     new(types.XRPLNumber("0")),
				ClosePaymentFee:    new(types.XRPLNumber("0")),
			},
			expected: nil,
		},
		{
			name: "fail - negative LoanServiceFee",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				LoanServiceFee:     new(types.XRPLNumber("-1")),
			},
			expected: ErrLoanSetLoanServiceFeeNegative,
		},
		{
			name: "fail - negative LatePaymentFee",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				LatePaymentFee:     new(types.XRPLNumber("-0.01")),
			},
			expected: ErrLoanSetLatePaymentFeeNegative,
		},
		{
			name: "fail - negative ClosePaymentFee",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				ClosePaymentFee:    new(types.XRPLNumber("-1")),
			},
			expected: ErrLoanSetClosePaymentFeeNegative,
		},
		{
			name: "fail - PaymentTotal zero",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				PaymentTotal:       new(types.PaymentTotal(0)),
			},
			expected: ErrLoanSetPaymentTotalInvalid,
		},
		{
			name: "fail - PaymentInterval explicit zero",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				PaymentInterval:    new(types.PaymentInterval(0)),
			},
			expected: ErrLoanSetPaymentIntervalInvalid,
		},
		{
			name: "fail - GracePeriod explicit zero",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				GracePeriod:        new(types.GracePeriod(0)),
			},
			expected: ErrLoanSetGracePeriodInvalid,
		},
		{
			name: "fail - GracePeriod below 60",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				PaymentInterval:    new(types.PaymentInterval(120)),
				GracePeriod:        new(types.GracePeriod(59)),
			},
			expected: ErrLoanSetGracePeriodInvalid,
		},
		{
			name: "pass - GracePeriod 60 when PaymentInterval omitted",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				GracePeriod:        new(types.GracePeriod(60)),
			},
			expected: nil,
		},
		{
			name: "fail - GracePeriod above default 60 when PaymentInterval omitted",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				GracePeriod:        new(types.GracePeriod(61)),
			},
			expected: ErrLoanSetGracePeriodInvalid,
		},
		{
			name: "fail - GracePeriod exceeds PaymentInterval",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				PaymentInterval:    new(types.PaymentInterval(120)),
				GracePeriod:        new(types.GracePeriod(121)),
			},
			expected: ErrLoanSetGracePeriodInvalid,
		},
		{
			name: "pass - GracePeriod equal to PaymentInterval",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				PaymentInterval:    new(types.PaymentInterval(120)),
				GracePeriod:        new(types.GracePeriod(120)),
			},
			expected: nil,
		},
		{
			name: "pass - explicit empty Data accepted by LoanSet preflight",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				Data:               new(types.Data("")),
			},
			expected: nil,
		},
		{
			name: "fail - odd-length Data",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				Data:               new(types.Data("ABC")),
			},
			expected: ErrLoanSetDataInvalid,
		},
		{
			name: "pass - valid single-signed CounterpartySignature",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				CounterpartySignature: &CounterpartySignature{
					SigningPubKey: "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A",
					TxnSignature:  "AABBCC",
				},
			},
			expected: nil,
		},
		{
			name: "pass - valid multisigned CounterpartySignature",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				CounterpartySignature: &CounterpartySignature{
					Signers: []types.Signer{{SignerData: types.SignerData{
						Account:       "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
						SigningPubKey: "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A",
						TxnSignature:  "AABBCC",
					}}},
				},
			},
			expected: nil,
		},
		{
			name: "fail - empty CounterpartySignature",
			tx: &LoanSet{
				BaseTx:                BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:          "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested:    types.XRPLNumber("100000"),
				CounterpartySignature: &CounterpartySignature{},
			},
			expected: ErrLoanSetCounterpartySignatureInvalid,
		},
		{
			name: "fail - CounterpartySignature missing TxnSignature",
			tx: &LoanSet{
				BaseTx:                BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:          "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested:    types.XRPLNumber("100000"),
				CounterpartySignature: &CounterpartySignature{SigningPubKey: "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A"},
			},
			expected: ErrLoanSetCounterpartySignatureInvalid,
		},
		{
			name: "fail - CounterpartySignature empty Signers",
			tx: &LoanSet{
				BaseTx:                BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:          "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested:    types.XRPLNumber("100000"),
				CounterpartySignature: &CounterpartySignature{Signers: []types.Signer{}},
			},
			expected: ErrLoanSetCounterpartySignatureInvalid,
		},
		{
			name: "fail - CounterpartySignature mixes Signers and SigningPubKey",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				CounterpartySignature: &CounterpartySignature{
					SigningPubKey: "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A",
					Signers: []types.Signer{{SignerData: types.SignerData{
						Account:       "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
						SigningPubKey: "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A",
						TxnSignature:  "AABBCC",
					}}},
				},
			},
			expected: ErrLoanSetCounterpartySignatureInvalid,
		},
		{
			name: "fail - CounterpartySignature invalid signer entry",
			tx: &LoanSet{
				BaseTx:             BaseTx{Account: "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5", TransactionType: LoanSetTx},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				CounterpartySignature: &CounterpartySignature{
					Signers: []types.Signer{{SignerData: types.SignerData{
						Account:       "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
						SigningPubKey: "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A",
						TxnSignature:  "AABBCC",
					}}},
				},
			},
			expected: ErrLoanSetCounterpartySignatureInvalid,
		},
		{
			name: "pass - inner Batch LoanSet with empty CounterpartySignature",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
					Flags:           types.TfInnerBatchTxn,
				},
				LoanBrokerID:          "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested:    types.XRPLNumber("100000"),
				CounterpartySignature: &CounterpartySignature{},
			},
			expected: nil,
		},
		{
			name: "fail - inner Batch LoanSet with populated single-signed CounterpartySignature",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
					Flags:           types.TfInnerBatchTxn,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				CounterpartySignature: &CounterpartySignature{
					SigningPubKey: "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A",
					TxnSignature:  "AABBCC",
				},
			},
			expected: ErrLoanSetCounterpartySignatureInvalid,
		},
		{
			name: "fail - inner Batch LoanSet with multisigned CounterpartySignature",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
					Flags:           types.TfInnerBatchTxn,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				CounterpartySignature: &CounterpartySignature{
					Signers: []types.Signer{{SignerData: types.SignerData{
						Account:       "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
						SigningPubKey: "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A",
						TxnSignature:  "AABBCC",
					}}},
				},
			},
			expected: ErrLoanSetCounterpartySignatureInvalid,
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			ok, err := testcase.tx.Validate()
			assert.Equal(t, ok, testcase.expected == nil)
			if testcase.expected != nil {
				assert.ErrorIs(t, err, testcase.expected)
			} else {
				require.NoError(t, err)
			}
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
