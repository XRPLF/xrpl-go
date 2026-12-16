package transaction

import (
	"encoding/json"
	"strings"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	loanSetTestAccount       = types.Address("rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5")
	loanSetTestBrokerID      = "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"
	loanSetTestPrincipal     = types.XRPLNumber("100000")
	loanSetTestSignerAccount = types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD")
	loanSetTestSecpKey       = "0330E7FC9D56BB25D6893BA3F317AE5BCF33B3291BD63DB32654A313222F7FD020"
	loanSetTestEdKey         = "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A"
	loanSetTestSig           = "3045022100D184EB4AE5956FF600E7536EE459345C7BBCF097A84CC61A93B9AF7197EDB98702201CEA8009B7BEEBAA2AACC0359B41C427C1C5B550A4CA4B80CF2174AF2D6D5DCE"
)

// countersignedLoanSet returns an otherwise valid LoanSet with the given flags and CounterpartySignature.
func countersignedLoanSet(flags uint32, signature *CounterpartySignature) *LoanSet {
	tx := &LoanSet{
		BaseTx: BaseTx{
			Account:         loanSetTestAccount,
			TransactionType: LoanSetTx,
			Flags:           flags,
		},
		LoanBrokerID:          loanSetTestBrokerID,
		PrincipalRequested:    loanSetTestPrincipal,
		CounterpartySignature: signature,
	}
	if types.IsFlagEnabled(flags, types.TfInnerBatchTxn) {
		tx.Counterparty = new(types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"))
	}
	return tx
}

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
				PaymentTotal:       new(types.PaymentTotal(12)),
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
				"PaymentTotal":       uint32(12),
			},
		},
		{
			name: "pass - explicit zero PaymentTotal",
			tx:   &LoanSet{PaymentTotal: new(types.PaymentTotal(0))},
			expected: FlatTransaction{
				"TransactionType":    LoanSetTx.String(),
				"LoanBrokerID":       "",
				"PrincipalRequested": "",
				"PaymentTotal":       uint32(0),
			},
		},
		{
			name: "pass - single CounterpartySignature",
			tx: &LoanSet{
				CounterpartySignature: &CounterpartySignature{
					SigningPubKey: loanSetTestSecpKey,
					TxnSignature:  loanSetTestSig,
				},
			},
			expected: FlatTransaction{
				"TransactionType":    LoanSetTx.String(),
				"LoanBrokerID":       "",
				"PrincipalRequested": "",
				"CounterpartySignature": map[string]any{
					"SigningPubKey": loanSetTestSecpKey,
					"TxnSignature":  loanSetTestSig,
				},
			},
		},
		{
			name: "pass - empty CounterpartySignature",
			tx:   &LoanSet{CounterpartySignature: &CounterpartySignature{}},
			expected: FlatTransaction{
				"TransactionType":       LoanSetTx.String(),
				"LoanBrokerID":          "",
				"PrincipalRequested":    "",
				"CounterpartySignature": map[string]any{},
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
		{
			name: "pass - explicit zero rates and overpayment fee",
			tx: &LoanSet{
				LoanBrokerID:            "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested:      types.XRPLNumber("100000"),
				OverpaymentFee:          new(uint32(0)),
				InterestRate:            new(types.InterestRate(0)),
				LateInterestRate:        new(types.InterestRate(0)),
				CloseInterestRate:       new(types.InterestRate(0)),
				OverpaymentInterestRate: new(types.InterestRate(0)),
			},
			expected: FlatTransaction{
				"TransactionType":         LoanSetTx.String(),
				"LoanBrokerID":            "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"PrincipalRequested":      "100000",
				"OverpaymentFee":          uint32(0),
				"InterestRate":            uint32(0),
				"LateInterestRate":        uint32(0),
				"CloseInterestRate":       uint32(0),
				"OverpaymentInterestRate": uint32(0),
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
				LoanOriginationFee:      new(types.XRPLNumber("")),
				LoanServiceFee:          new(types.XRPLNumber("")),
				LatePaymentFee:          new(types.XRPLNumber("")),
				ClosePaymentFee:         new(types.XRPLNumber("")),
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
				"LoanOriginationFee":      "",
				"LoanServiceFee":          "",
				"LatePaymentFee":          "",
				"ClosePaymentFee":         "",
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

	t.Run("json.Marshal preserves empty fee pointers and omits nil fee pointers", func(t *testing.T) {
		withEmpty := validLoanSet(func(tx *LoanSet) {
			tx.LoanOriginationFee = new(types.XRPLNumber(""))
			tx.LoanServiceFee = new(types.XRPLNumber(""))
			tx.LatePaymentFee = new(types.XRPLNumber(""))
			tx.ClosePaymentFee = new(types.XRPLNumber(""))
		})
		raw, err := json.Marshal(withEmpty)
		require.NoError(t, err)
		var decoded map[string]any
		require.NoError(t, json.Unmarshal(raw, &decoded))
		for _, field := range []string{"LoanOriginationFee", "LoanServiceFee", "LatePaymentFee", "ClosePaymentFee"} {
			val, ok := decoded[field]
			require.True(t, ok, "expected %s in JSON", field)
			require.Empty(t, val)
		}

		withNil := validLoanSet()
		rawNil, err := json.Marshal(withNil)
		require.NoError(t, err)
		var decodedNil map[string]any
		require.NoError(t, json.Unmarshal(rawNil, &decodedNil))
		for _, field := range []string{"LoanOriginationFee", "LoanServiceFee", "LatePaymentFee", "ClosePaymentFee"} {
			_, ok := decodedNil[field]
			require.False(t, ok, "did not expect nil %s in JSON", field)
		}
	})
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
	signerFor := func(account types.Address, pubKey, signature string) []types.Signer {
		return []types.Signer{{SignerData: types.SignerData{Account: account, SigningPubKey: pubKey, TxnSignature: signature}}}
	}
	signers := func(pubKey, signature string) []types.Signer {
		return signerFor(loanSetTestSignerAccount, pubKey, signature)
	}
	maxSimulatedSigners := orderedTransactionSigners(t, types.MaxTransactionSigners)
	for i := range maxSimulatedSigners {
		maxSimulatedSigners[i].SignerData.SigningPubKey = ""
		maxSimulatedSigners[i].SignerData.TxnSignature = ""
	}

	testcases := []struct {
		name     string
		tx       *LoanSet
		expected error
	}{
		// Base transaction and required fields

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

		// PaymentTotal

		{
			name: "fail - explicit zero PaymentTotal",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				PaymentTotal:       new(types.PaymentTotal(0)),
			},
			expected: ErrLoanSetPaymentTotalInvalid,
		},
		{
			name: "pass - PaymentTotal of one",
			tx: &LoanSet{
				BaseTx: BaseTx{
					Account:         "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
					TransactionType: LoanSetTx,
				},
				LoanBrokerID:       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				PrincipalRequested: types.XRPLNumber("100000"),
				PaymentTotal:       new(types.PaymentTotal(1)),
			},
			expected: nil,
		},
		// LoanBrokerID, PrincipalRequested, fees, and Data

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
			name: "fail - LoanOriginationFee int32 exponent wraparound",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.PrincipalRequested = types.XRPLNumber("1")
				tx.LoanOriginationFee = new(types.XRPLNumber("1e-4294967295"))
			}),
			expected: ErrLoanSetLoanOriginationFeeInvalid,
		},
		{
			name: "fail - PrincipalRequested non-canonical STNumber whitespace",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.PrincipalRequested = types.XRPLNumber(" 2 ")
			}),
			expected: ErrLoanSetPrincipalRequestedInvalid,
		},
		{
			name: "fail - PrincipalRequested missing integer digit",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.PrincipalRequested = types.XRPLNumber(".5")
			}),
			expected: ErrLoanSetPrincipalRequestedInvalid,
		},
		{
			name: "fail - PrincipalRequested trailing decimal point",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.PrincipalRequested = types.XRPLNumber("1.")
			}),
			expected: ErrLoanSetPrincipalRequestedInvalid,
		},
		{
			name: "fail - PrincipalRequested underflow exponent",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.PrincipalRequested = types.XRPLNumber("1e-40000")
			}),
			expected: ErrLoanSetPrincipalRequestedInvalid,
		},
		{
			name: "fail - empty LoanOriginationFee pointer",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.LoanOriginationFee = new(types.XRPLNumber(""))
			}),
			expected: ErrLoanSetLoanOriginationFeeInvalid,
		},
		{
			name: "fail - empty LoanServiceFee pointer",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.LoanServiceFee = new(types.XRPLNumber(""))
			}),
			expected: ErrLoanSetLoanServiceFeeInvalid,
		},
		{
			name: "fail - empty LatePaymentFee pointer",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.LatePaymentFee = new(types.XRPLNumber(""))
			}),
			expected: ErrLoanSetLatePaymentFeeInvalid,
		},
		{
			name: "fail - empty ClosePaymentFee pointer",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.ClosePaymentFee = new(types.XRPLNumber(""))
			}),
			expected: ErrLoanSetClosePaymentFeeInvalid,
		},
		{
			name: "fail - TfLoanOverpayment with OverpaymentInterestRate + OverpaymentFee equal to 100%",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.Flags = TfLoanOverpayment
				tx.OverpaymentInterestRate = new(types.InterestRate(50000))
				tx.OverpaymentFee = new(uint32(50000))
			}),
			expected: ErrLoanSetOverpaymentRateSumTooHigh,
		},
		{
			name: "fail - TfLoanOverpayment with OverpaymentInterestRate at 100% and omitted OverpaymentFee",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.Flags = TfLoanOverpayment
				tx.OverpaymentInterestRate = new(types.InterestRate(100000))
			}),
			expected: ErrLoanSetOverpaymentRateSumTooHigh,
		},
		{
			name: "fail - TfLoanOverpayment with OverpaymentFee at 100% and omitted OverpaymentInterestRate",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.Flags = TfLoanOverpayment
				tx.OverpaymentFee = new(uint32(100000))
			}),
			expected: ErrLoanSetOverpaymentRateSumTooHigh,
		},
		{
			name: "fail - TfLoanOverpayment with OverpaymentInterestRate + OverpaymentFee above 100%",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.Flags = TfLoanOverpayment
				tx.OverpaymentInterestRate = new(types.InterestRate(60000))
				tx.OverpaymentFee = new(uint32(50000))
			}),
			expected: ErrLoanSetOverpaymentRateSumTooHigh,
		},
		{
			name: "pass - TfLoanOverpayment with OverpaymentInterestRate + OverpaymentFee just below 100%",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.Flags = TfLoanOverpayment
				tx.OverpaymentInterestRate = new(types.InterestRate(50000))
				tx.OverpaymentFee = new(uint32(49999))
			}),
			expected: nil,
		},
		{
			name: "pass - OverpaymentInterestRate + OverpaymentFee at 200% without TfLoanOverpayment",
			tx: validLoanSet(func(tx *LoanSet) {
				tx.OverpaymentInterestRate = new(types.InterestRate(100000))
				tx.OverpaymentFee = new(uint32(100000))
			}),
			expected: nil,
		},

		// CounterpartySignature: unsigned and single signature

		{name: "pass - empty for simulation", tx: countersignedLoanSet(0, &CounterpartySignature{})},
		{name: "pass - SigningPubKey without TxnSignature for simulation", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: loanSetTestSecpKey})},
		{name: "pass - secp256k1 single signature", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: loanSetTestSecpKey, TxnSignature: loanSetTestSig})},
		{name: "pass - secp256k1 02 single signature", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: "02" + loanSetTestSecpKey[2:], TxnSignature: loanSetTestSig})},
		{name: "pass - ed25519 single signature", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: loanSetTestEdKey, TxnSignature: loanSetTestSig})},
		{name: "pass - lowercase ed25519 prefix", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: "ed" + loanSetTestEdKey[2:], TxnSignature: loanSetTestSig})},
		{name: "fail - uncompressed key prefix", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: "04" + loanSetTestSecpKey[2:], TxnSignature: loanSetTestSig}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - 32-byte key", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: loanSetTestSecpKey[:64], TxnSignature: loanSetTestSig}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - 34-byte key", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: loanSetTestSecpKey + "00", TxnSignature: loanSetTestSig}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - non-hex key", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: loanSetTestSecpKey[:64] + "ZZ", TxnSignature: loanSetTestSig}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - odd-length TxnSignature", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: loanSetTestSecpKey, TxnSignature: loanSetTestSig[1:]}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - non-hex TxnSignature", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: loanSetTestSecpKey, TxnSignature: "ZZ" + loanSetTestSig[2:]}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - TxnSignature without SigningPubKey", tx: countersignedLoanSet(0, &CounterpartySignature{TxnSignature: loanSetTestSig}), expected: ErrInvalidCounterpartySignature},

		// CounterpartySignature: Signers

		{name: "pass - multisignature", tx: countersignedLoanSet(0, &CounterpartySignature{Signers: signers(loanSetTestSecpKey, loanSetTestSig)})},
		{name: "pass - simulated multisignature without signer signatures", tx: countersignedLoanSet(0, &CounterpartySignature{Signers: signers(loanSetTestSecpKey, "")})},
		{name: "pass - simulated multisignature without signer key or signature", tx: countersignedLoanSet(0, &CounterpartySignature{Signers: signers("", "")})},
		{name: "pass - untagged X-address Signer Account", tx: countersignedLoanSet(0, &CounterpartySignature{Signers: signerFor(xAddr(t, string(loanSetTestSignerAccount), 0, false), loanSetTestSecpKey, "")})},
		{name: "pass - simulated multisignature at maximum signers", tx: countersignedLoanSet(0, &CounterpartySignature{Signers: maxSimulatedSigners})},
		{name: "fail - SigningPubKey with Signers", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: loanSetTestSecpKey, Signers: signers(loanSetTestSecpKey, loanSetTestSig)}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - TxnSignature with Signers", tx: countersignedLoanSet(0, &CounterpartySignature{TxnSignature: loanSetTestSig, Signers: signers(loanSetTestSecpKey, loanSetTestSig)}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - SigningPubKey and TxnSignature with Signers", tx: countersignedLoanSet(0, &CounterpartySignature{SigningPubKey: loanSetTestSecpKey, TxnSignature: loanSetTestSig, Signers: signers(loanSetTestSecpKey, loanSetTestSig)}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - odd-length Signer TxnSignature", tx: countersignedLoanSet(0, &CounterpartySignature{Signers: signers(loanSetTestSecpKey, loanSetTestSig[1:])}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - non-hex Signer SigningPubKey", tx: countersignedLoanSet(0, &CounterpartySignature{Signers: signers("ZZ"+loanSetTestSecpKey[2:], loanSetTestSig)}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - unsupported nonempty Signer SigningPubKey", tx: countersignedLoanSet(0, &CounterpartySignature{Signers: signers("00", "AB")}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - Signer TxnSignature without SigningPubKey", tx: countersignedLoanSet(0, &CounterpartySignature{Signers: signers("", loanSetTestSig)}), expected: ErrInvalidCounterpartySignature},

		// CounterpartySignature: inner Batch transaction

		{name: "pass - empty on an inner Batch transaction", tx: countersignedLoanSet(types.TfInnerBatchTxn, &CounterpartySignature{})},
		{name: "fail - SigningPubKey on an inner Batch transaction", tx: countersignedLoanSet(types.TfInnerBatchTxn, &CounterpartySignature{SigningPubKey: loanSetTestSecpKey}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - TxnSignature on an inner Batch transaction", tx: countersignedLoanSet(types.TfInnerBatchTxn, &CounterpartySignature{TxnSignature: loanSetTestSig}), expected: ErrInvalidCounterpartySignature},
		{name: "fail - Signers on an inner Batch transaction", tx: countersignedLoanSet(types.TfInnerBatchTxn, &CounterpartySignature{Signers: signers(loanSetTestSecpKey, "")}), expected: ErrInvalidCounterpartySignature},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			ok, err := testcase.tx.Validate()
			assert.Equal(t, testcase.expected == nil, ok)
			if testcase.expected != nil {
				require.ErrorIs(t, err, testcase.expected)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestLoanSet_ValidatePaymentSchedule(t *testing.T) {
	t.Parallel()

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
			t.Parallel()
			tx := validLoanSet()
			tx.PaymentInterval = tt.paymentInterval
			tx.GracePeriod = tt.gracePeriod
			ok, err := tx.Validate()
			require.Equal(t, tt.wantErr == nil, ok)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestLoanSet_ValidateInnerBatchCounterparty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		flags        uint32
		counterparty *types.Address
		wantErr      error
	}{
		{name: "inner Batch without Counterparty", flags: types.TfInnerBatchTxn, wantErr: ErrLoanSetInnerBatchCounterpartyRequired},
		{name: "inner Batch with combined flags and no Counterparty", flags: types.TfInnerBatchTxn | TfLoanOverpayment, wantErr: ErrLoanSetInnerBatchCounterpartyRequired},
		{name: "inner Batch with empty Counterparty", flags: types.TfInnerBatchTxn, counterparty: new(types.Address("")), wantErr: ErrLoanSetCounterpartyInvalid},
		{name: "inner Batch with invalid Counterparty", flags: types.TfInnerBatchTxn, counterparty: new(types.Address("invalid")), wantErr: ErrLoanSetCounterpartyInvalid},
		{name: "inner Batch with valid Counterparty", flags: types.TfInnerBatchTxn | TfLoanOverpayment, counterparty: new(types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tx := validLoanSet()
			tx.Flags = tt.flags
			tx.Counterparty = tt.counterparty
			ok, err := tx.Validate()
			require.Equal(t, tt.wantErr == nil, ok)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestLoanSet_ValidateCounterpartySignerList(t *testing.T) {
	signerFor := func(account types.Address) []types.Signer {
		return []types.Signer{{SignerData: types.SignerData{Account: account, SigningPubKey: loanSetTestSecpKey}}}
	}

	sorted := orderedTransactionSigners(t, types.MaxTransactionSigners+1)
	for i := range sorted {
		sorted[i].SignerData.SigningPubKey = ""
		sorted[i].SignerData.TxnSignature = ""
	}

	tests := []struct {
		name    string
		signers []types.Signer
		wantErr error
	}{
		{name: "too many", signers: sorted, wantErr: errTooManyTransactionSigners},
		{name: "unsorted", signers: []types.Signer{sorted[1], sorted[0]}, wantErr: errUnsortedTransactionSigners},
		{name: "duplicate", signers: []types.Signer{sorted[0], sorted[0]}, wantErr: errDuplicateTransactionSigner},
		{name: "missing Signer Account", signers: signerFor(""), wantErr: ErrSignerAccountShouldBeString},
		{name: "malformed Signer Account", signers: signerFor("rInvalid"), wantErr: ErrSignerAccountShouldBeString},
		{name: "tagged X-address Signer Account", signers: signerFor(xAddr(t, string(loanSetTestSignerAccount), 1, true)), wantErr: ErrSignerAccountTagNotAllowed},
		{name: "ACCOUNT_ZERO Signer Account", signers: signerFor("rrrrrrrrrrrrrrrrrrrrrhoLvTp"), wantErr: ErrSignerAccountZero},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := countersignedLoanSet(0, &CounterpartySignature{Signers: tt.signers})
			ok, err := tx.Validate()
			require.False(t, ok)
			require.ErrorIs(t, err, ErrInvalidCounterpartySignature)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}

	t.Run("STNumber parse errors wrap underlying cause", func(t *testing.T) {
		tx := validLoanSet(func(tx *LoanSet) {
			tx.PrincipalRequested = types.XRPLNumber("1e-40000")
		})
		ok, err := tx.Validate()
		require.False(t, ok)
		require.ErrorIs(t, err, ErrLoanSetPrincipalRequestedInvalid)
		require.ErrorIs(t, err, bctypes.ErrNumberUnderflow)
	})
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

func TestLoanSet_CounterpartySignersEncoding(t *testing.T) {
	tests := []struct {
		name               string
		signerAccount      types.Address
		signingPubKey, txn string
	}{
		{name: "signed multisigner", signerAccount: loanSetTestSignerAccount, signingPubKey: loanSetTestSecpKey, txn: loanSetTestSig},
		{name: "simulated multisigner without signature", signerAccount: loanSetTestSignerAccount, signingPubKey: loanSetTestSecpKey},
		{name: "simulated multisigner without key or signature", signerAccount: loanSetTestSignerAccount},
		{name: "untagged X-address multisigner", signerAccount: xAddr(t, string(loanSetTestSignerAccount), 0, false), signingPubKey: loanSetTestSecpKey, txn: loanSetTestSig},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := countersignedLoanSet(0, &CounterpartySignature{Signers: []types.Signer{{SignerData: types.SignerData{
				Account: tt.signerAccount, SigningPubKey: tt.signingPubKey, TxnSignature: tt.txn,
			}}}})
			tx.Fee = types.XRPCurrencyAmount(10)
			tx.Sequence = 1
			ok, err := tx.Validate()
			require.NoError(t, err)
			require.True(t, ok)

			flatSigner := map[string]any{"Account": tt.signerAccount.String(), "SigningPubKey": tt.signingPubKey, "TxnSignature": tt.txn}
			flat := tx.Flatten()
			require.Equal(t, map[string]any{"Signers": []map[string]any{{"Signer": flatSigner}}}, flat["CounterpartySignature"])

			encoded, err := binarycodec.Encode(flat)
			require.NoError(t, err)
			decoded, err := binarycodec.Decode(encoded)
			require.NoError(t, err)
			decodedSigner := map[string]any{"Account": string(loanSetTestSignerAccount), "SigningPubKey": tt.signingPubKey, "TxnSignature": tt.txn}
			require.Equal(t, map[string]any{"Signers": []any{map[string]any{"Signer": decodedSigner}}}, decoded["CounterpartySignature"])
		})
	}
}

func TestLoanSet_CounterpartySignaturePlaceholderEncoding(t *testing.T) {
	tests := []struct {
		name      string
		signature *CounterpartySignature
		expected  string
	}{
		{
			name:      "empty object",
			signature: &CounterpartySignature{},
			expected:  "E025E1",
		},
		{
			name: "simulated multisigner without key or signature",
			signature: &CounterpartySignature{Signers: []types.Signer{{SignerData: types.SignerData{
				Account: loanSetTestSignerAccount,
			}}}},
			expected: "E025F3E010730074008114D28B177E48D9A8D057E70F7E464B498367281B98E1F1E1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := binarycodec.Encode(map[string]any{"CounterpartySignature": tt.signature.Flatten()})
			require.NoError(t, err)
			require.Equal(t, tt.expected, encoded)
		})
	}
}
