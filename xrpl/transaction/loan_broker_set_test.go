package transaction

import (
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoanBrokerSet_TxType(t *testing.T) {
	tx := &LoanBrokerSet{}
	assert.Equal(t, LoanBrokerSetTx, tx.TxType())
}

func TestLoanBrokerSet_Flatten(t *testing.T) {
	managementFeeRate := types.InterestRate(1000)
	coverRateMinimum := types.InterestRate(5000)

	testcases := []struct {
		name     string
		tx       *LoanBrokerSet
		expected FlatTransaction
	}{
		{
			name: "pass - empty",
			tx:   &LoanBrokerSet{},
			expected: FlatTransaction{
				"TransactionType": LoanBrokerSetTx.String(),
				"VaultID":         "",
			},
		},
		{
			name: "pass - complete",
			tx: &LoanBrokerSet{
				BaseTx: BaseTx{
					Account:            "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					Fee:                1000000,
					Sequence:           1,
					LastLedgerSequence: 3000000,
				},
				VaultID:           "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				ManagementFeeRate: &managementFeeRate,
				CoverRateMinimum:  &coverRateMinimum,
			},
			expected: FlatTransaction{
				"TransactionType":    LoanBrokerSetTx.String(),
				"Account":            "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				"Fee":                "1000000",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(3000000),
				"VaultID":            "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"ManagementFeeRate":  uint32(1000),
				"CoverRateMinimum":   uint32(5000),
			},
		},
		{
			name: "pass - preserves explicit zero rates and empty Data",
			tx: &LoanBrokerSet{
				BaseTx: BaseTx{
					Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				},
				VaultID:              "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				Data:                 new(types.Data("")),
				ManagementFeeRate:    new(types.InterestRate(0)),
				CoverRateMinimum:     new(types.InterestRate(0)),
				CoverRateLiquidation: new(types.InterestRate(0)),
			},
			expected: FlatTransaction{
				"TransactionType":      LoanBrokerSetTx.String(),
				"Account":              "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				"VaultID":              "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"Data":                 "",
				"ManagementFeeRate":    uint32(0),
				"CoverRateMinimum":     uint32(0),
				"CoverRateLiquidation": uint32(0),
			},
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			assert.Equal(t, testcase.expected, testcase.tx.Flatten())
		})
	}
}

func validLoanBrokerSet(mods ...func(*LoanBrokerSet)) *LoanBrokerSet {
	tx := &LoanBrokerSet{
		BaseTx: BaseTx{
			Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
			TransactionType: LoanBrokerSetTx,
		},
		VaultID: "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
	}
	for _, mod := range mods {
		mod(tx)
	}
	return tx
}

func TestLoanBrokerSet_Validate(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *LoanBrokerSet
		expected error
	}{
		{
			name:     "fail - base tx invalid",
			tx:       validLoanBrokerSet(func(tx *LoanBrokerSet) { tx.Account = "" }),
			expected: ErrInvalidAccount,
		},
		{
			name:     "fail - VaultID required",
			tx:       validLoanBrokerSet(func(tx *LoanBrokerSet) { tx.VaultID = "" }),
			expected: ErrLoanBrokerSetVaultIDRequired,
		},
		{
			name: "fail - VaultID invalid",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.VaultID = "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F43"
			}),
			expected: ErrLoanBrokerSetVaultIDInvalid,
		},
		{
			name:     "fail - Data too long",
			tx:       validLoanBrokerSet(func(tx *LoanBrokerSet) { tx.Data = new(types.Data("A" + strings.Repeat("B", 512))) }),
			expected: ErrLoanBrokerSetDataInvalid,
		},
		{
			name:     "fail - ManagementFeeRate too high",
			tx:       validLoanBrokerSet(func(tx *LoanBrokerSet) { tx.ManagementFeeRate = new(types.InterestRate(10001)) }),
			expected: ErrLoanBrokerSetManagementFeeRateInvalid,
		},
		{
			name:     "fail - CoverRateMinimum too high",
			tx:       validLoanBrokerSet(func(tx *LoanBrokerSet) { tx.CoverRateMinimum = new(types.InterestRate(100001)) }),
			expected: ErrLoanBrokerSetCoverRateMinimumInvalid,
		},
		{
			name: "fail - LoanBrokerID invalid",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F43"))
			}),
			expected: ErrLoanBrokerSetLoanBrokerIDInvalid,
		},
		{
			name:     "fail - DebtMaximum invalid",
			tx:       validLoanBrokerSet(func(tx *LoanBrokerSet) { tx.DebtMaximum = new(types.XRPLNumber("invalid")) }),
			expected: ErrLoanBrokerSetDebtMaximumInvalid,
		},
		{
			name:     "fail - DebtMaximum negative",
			tx:       validLoanBrokerSet(func(tx *LoanBrokerSet) { tx.DebtMaximum = new(types.XRPLNumber("-1")) }),
			expected: ErrLoanBrokerSetDebtMaximumNegative,
		},
		{
			name:     "fail - CoverRateLiquidation too high",
			tx:       validLoanBrokerSet(func(tx *LoanBrokerSet) { tx.CoverRateLiquidation = new(types.InterestRate(100001)) }),
			expected: ErrLoanBrokerSetCoverRateLiquidationInvalid,
		},
		{
			name:     "fail - CoverRateMinimum without CoverRateLiquidation",
			tx:       validLoanBrokerSet(func(tx *LoanBrokerSet) { tx.CoverRateMinimum = new(types.InterestRate(5000)) }),
			expected: ErrLoanBrokerSetCoverRatesMismatch,
		},
		{
			name:     "fail - CoverRateLiquidation without CoverRateMinimum",
			tx:       validLoanBrokerSet(func(tx *LoanBrokerSet) { tx.CoverRateLiquidation = new(types.InterestRate(1)) }),
			expected: ErrLoanBrokerSetCoverRatesMismatch,
		},
		{
			name: "pass - complete",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.ManagementFeeRate = new(types.InterestRate(1000))
				tx.CoverRateMinimum = new(types.InterestRate(5000))
				tx.CoverRateLiquidation = new(types.InterestRate(1))
			}),
			expected: nil,
		},
		{
			name: "fail - zero VaultID",
			tx: &LoanBrokerSet{
				BaseTx:  BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerSetTx},
				VaultID: strings.Repeat("0", 64),
			},
			expected: ErrLoanBrokerSetVaultIDInvalid,
		},
		{
			name: "fail - zero LoanBrokerID",
			tx: &LoanBrokerSet{
				BaseTx:       BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerSetTx},
				VaultID:      "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				LoanBrokerID: new(types.LoanBrokerID(strings.Repeat("0", 64))),
			},
			expected: ErrLoanBrokerSetLoanBrokerIDInvalid,
		},
		{
			name: "fail - LoanBrokerID with ManagementFeeRate",
			tx: &LoanBrokerSet{
				BaseTx:            BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerSetTx},
				VaultID:           "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				LoanBrokerID:      new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430")),
				ManagementFeeRate: new(types.InterestRate(1000)),
			},
			expected: ErrLoanBrokerSetImmutableFieldsOnUpdate,
		},
		{
			name: "fail - LoanBrokerID with CoverRateMinimum",
			tx: &LoanBrokerSet{
				BaseTx:           BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerSetTx},
				VaultID:          "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				LoanBrokerID:     new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430")),
				CoverRateMinimum: new(types.InterestRate(5000)),
			},
			expected: ErrLoanBrokerSetImmutableFieldsOnUpdate,
		},
		{
			name: "fail - LoanBrokerID with CoverRateLiquidation",
			tx: &LoanBrokerSet{
				BaseTx:               BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerSetTx},
				VaultID:              "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				LoanBrokerID:         new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430")),
				CoverRateLiquidation: new(types.InterestRate(1)),
			},
			expected: ErrLoanBrokerSetImmutableFieldsOnUpdate,
		},
		{
			name: "fail - LoanBrokerID with explicit zero ManagementFeeRate",
			tx: &LoanBrokerSet{
				BaseTx:            BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerSetTx},
				VaultID:           "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				LoanBrokerID:      new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430")),
				ManagementFeeRate: new(types.InterestRate(0)),
			},
			expected: ErrLoanBrokerSetImmutableFieldsOnUpdate,
		},
		{
			name: "pass - LoanBrokerID update with mutable fields and empty Data to clear metadata",
			tx: &LoanBrokerSet{
				BaseTx:       BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerSetTx},
				VaultID:      "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				LoanBrokerID: new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430")),
				Data:         new(types.Data("")),
				DebtMaximum:  new(types.XRPLNumber("9223372036854775807")),
			},
			expected: nil,
		},
		{
			name: "fail - DebtMaximum negative",
			tx: &LoanBrokerSet{
				BaseTx:      BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerSetTx},
				VaultID:     "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				DebtMaximum: new(types.XRPLNumber("-1")),
			},
			expected: ErrLoanBrokerSetDebtMaximumNegative,
		},
		{
			name: "fail - DebtMaximum exceeds max MPT amount",
			tx: &LoanBrokerSet{
				BaseTx:      BaseTx{Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds", TransactionType: LoanBrokerSetTx},
				VaultID:     "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				DebtMaximum: new(types.XRPLNumber("9223372036854775808")),
			},
			expected: ErrLoanBrokerSetDebtMaximumTooHigh,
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
