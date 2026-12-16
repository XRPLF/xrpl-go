package transaction

import (
	"strings"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	loanBrokerSetTestDomainID     = "A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9"
	loanBrokerSetTestLoanBrokerID = "C91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F431"
	loanBrokerSetTestZeroDomainID = "0000000000000000000000000000000000000000000000000000000000000000"
)

func TestLoanBrokerSet_TxType(t *testing.T) {
	tx := &LoanBrokerSet{}
	assert.Equal(t, LoanBrokerSetTx, tx.TxType())
}

func TestLoanBrokerSet_Flags(t *testing.T) {
	t.Parallel()
	tx := &LoanBrokerSet{
		BaseTx: BaseTx{
			Flags: 0x80000000,
		},
	}
	tx.SetLoanBrokerPrivateFlag()
	assert.Equal(t, uint32(0x80010000), tx.Flags)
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
		{
			name: "pass - with TfLoanBrokerPrivate and DomainID",
			tx: &LoanBrokerSet{
				BaseTx: BaseTx{
					Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					Flags:   TfLoanBrokerPrivate,
				},
				VaultID:  "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				DomainID: types.DomainID(loanBrokerSetTestDomainID),
			},
			expected: FlatTransaction{
				"TransactionType": LoanBrokerSetTx.String(),
				"Account":         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				"Flags":           TfLoanBrokerPrivate,
				"VaultID":         "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"DomainID":        loanBrokerSetTestDomainID,
			},
		},
		{
			name: "pass - modify clearing DomainID sentinel",
			tx: &LoanBrokerSet{
				BaseTx: BaseTx{
					Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				},
				VaultID:      "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				LoanBrokerID: new(types.LoanBrokerID(loanBrokerSetTestLoanBrokerID)),
				DomainID:     types.DomainID(loanBrokerSetTestZeroDomainID),
			},
			expected: FlatTransaction{
				"TransactionType": LoanBrokerSetTx.String(),
				"Account":         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				"VaultID":         "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"LoanBrokerID":    loanBrokerSetTestLoanBrokerID,
				"DomainID":        loanBrokerSetTestZeroDomainID,
			},
		},
		{
			name: "pass - explicit empty string pointers preserved (rejected by Validate)",
			tx: &LoanBrokerSet{
				BaseTx: BaseTx{
					Account: "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				},
				VaultID:      "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				LoanBrokerID: new(types.LoanBrokerID("")),
				DebtMaximum:  new(types.XRPLNumber("")),
				DomainID:     types.DomainID(""),
			},
			expected: FlatTransaction{
				"TransactionType": LoanBrokerSetTx.String(),
				"Account":         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				"VaultID":         "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"LoanBrokerID":    "",
				"DebtMaximum":     "",
				"DomainID":        "",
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
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.VaultID = strings.Repeat("0", 64)
			}),
			expected: ErrLoanBrokerSetVaultIDInvalid,
		},
		{
			name: "fail - zero LoanBrokerID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID(strings.Repeat("0", 64)))
			}),
			expected: ErrLoanBrokerSetLoanBrokerIDInvalid,
		},
		{
			name: "fail - empty LoanBrokerID pointer",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID(""))
			}),
			expected: ErrLoanBrokerSetLoanBrokerIDInvalid,
		},
		{
			name: "fail - LoanBrokerID with ManagementFeeRate",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"))
				tx.ManagementFeeRate = new(types.InterestRate(1000))
			}),
			expected: ErrLoanBrokerSetImmutableFieldsOnUpdate,
		},
		{
			name: "fail - LoanBrokerID with CoverRateMinimum",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"))
				tx.CoverRateMinimum = new(types.InterestRate(5000))
			}),
			expected: ErrLoanBrokerSetImmutableFieldsOnUpdate,
		},
		{
			name: "fail - LoanBrokerID with CoverRateLiquidation",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"))
				tx.CoverRateLiquidation = new(types.InterestRate(1))
			}),
			expected: ErrLoanBrokerSetImmutableFieldsOnUpdate,
		},
		{
			name: "fail - LoanBrokerID with explicit zero ManagementFeeRate",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"))
				tx.ManagementFeeRate = new(types.InterestRate(0))
			}),
			expected: ErrLoanBrokerSetImmutableFieldsOnUpdate,
		},
		{
			name: "pass - LoanBrokerID update with mutable fields and empty Data to clear metadata",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"))
				tx.Data = new(types.Data(""))
				tx.DebtMaximum = new(types.XRPLNumber("9223372036854775807"))
			}),
			expected: nil,
		},
		{
			name: "fail - DebtMaximum exceeds max MPT amount",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.DebtMaximum = new(types.XRPLNumber("9223372036854775810"))
			}),
			expected: ErrLoanBrokerSetDebtMaximumTooHigh,
		},
		{
			name: "fail - DebtMaximum unrepresentable without rounding",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.DebtMaximum = new(types.XRPLNumber("9223372036854775808"))
			}),
			expected: ErrLoanBrokerSetDebtMaximumInvalid,
		},
		{
			name: "fail - DebtMaximum non-canonical whitespace",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.DebtMaximum = new(types.XRPLNumber(" 2 "))
			}),
			expected: ErrLoanBrokerSetDebtMaximumInvalid,
		},
		{
			name: "fail - DebtMaximum underflow exponent",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.DebtMaximum = new(types.XRPLNumber("1e-40000"))
			}),
			expected: ErrLoanBrokerSetDebtMaximumInvalid,
		},
		{
			name: "fail - empty DebtMaximum pointer",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.DebtMaximum = new(types.XRPLNumber(""))
			}),
			expected: ErrLoanBrokerSetDebtMaximumInvalid,
		},
		{
			name: "fail - Data odd-length hex",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.Data = new(types.Data("ABC"))
			}),
			expected: ErrLoanBrokerSetDataInvalid,
		},
		{
			name: "pass - create private broker without DomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.SetLoanBrokerPrivateFlag()
			}),
			expected: nil,
		},
		{
			name: "pass - create private broker with DomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.SetLoanBrokerPrivateFlag()
				tx.DomainID = types.DomainID(loanBrokerSetTestDomainID)
			}),
			expected: nil,
		},
		{
			name: "fail - create with DomainID without TfLoanBrokerPrivate",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.DomainID = types.DomainID(loanBrokerSetTestDomainID)
			}),
			expected: ErrLoanBrokerSetDomainIDRequiresPrivateFlag,
		},
		{
			name: "fail - create with zero DomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.SetLoanBrokerPrivateFlag()
				tx.DomainID = types.DomainID(loanBrokerSetTestZeroDomainID)
			}),
			expected: ErrLoanBrokerSetDomainIDInvalid,
		},
		{
			name: "fail - create with empty DomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.SetLoanBrokerPrivateFlag()
				tx.DomainID = types.DomainID("")
			}),
			expected: ErrLoanBrokerSetDomainIDInvalid,
		},
		{
			name: "fail - create with invalid DomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.SetLoanBrokerPrivateFlag()
				tx.DomainID = types.DomainID("not-a-valid-domain-id")
			}),
			expected: ErrLoanBrokerSetDomainIDInvalid,
		},
		{
			name: "fail - create with invalid DomainID without TfLoanBrokerPrivate",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.DomainID = types.DomainID("not-a-valid-domain-id")
			}),
			expected: ErrLoanBrokerSetDomainIDRequiresPrivateFlag,
		},
		{
			name: "pass - modify with valid DomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID(loanBrokerSetTestLoanBrokerID))
				tx.DomainID = types.DomainID(loanBrokerSetTestDomainID)
			}),
			expected: nil,
		},
		{
			name: "pass - modify with zero DomainID to clear",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID(loanBrokerSetTestLoanBrokerID))
				tx.DomainID = types.DomainID(loanBrokerSetTestZeroDomainID)
			}),
			expected: nil,
		},
		{
			name: "fail - modify with empty DomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID(loanBrokerSetTestLoanBrokerID))
				tx.DomainID = types.DomainID("")
			}),
			expected: ErrLoanBrokerSetDomainIDInvalid,
		},
		{
			name: "fail - modify with invalid DomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID(loanBrokerSetTestLoanBrokerID))
				tx.DomainID = types.DomainID("not-a-valid-domain-id")
			}),
			expected: ErrLoanBrokerSetDomainIDInvalid,
		},
		{
			name: "fail - modify with TfLoanBrokerPrivate flag",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID(loanBrokerSetTestLoanBrokerID))
				tx.SetLoanBrokerPrivateFlag()
			}),
			expected: ErrLoanBrokerSetPrivateFlagImmutable,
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

func TestLoanBrokerSet_SharedErrorWrapping(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name         string
		tx           *LoanBrokerSet
		expectedErr  error
		expectedWrap error
	}{
		{
			name: "invalid DomainID wraps ErrInvalidDomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.SetLoanBrokerPrivateFlag()
				tx.DomainID = types.DomainID("not-a-valid-domain-id")
			}),
			expectedErr:  ErrLoanBrokerSetDomainIDInvalid,
			expectedWrap: ErrInvalidDomainID,
		},
		{
			name: "immutable private flag wraps ErrInvalidFlags",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID(loanBrokerSetTestLoanBrokerID))
				tx.SetLoanBrokerPrivateFlag()
			}),
			expectedErr:  ErrLoanBrokerSetPrivateFlagImmutable,
			expectedWrap: ErrInvalidFlags,
		},
		{
			name: "fail - DebtMaximum parse error wraps underlying cause",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.DebtMaximum = new(types.XRPLNumber("1e-40000"))
			}),
			expectedErr:  ErrLoanBrokerSetDebtMaximumInvalid,
			expectedWrap: bctypes.ErrNumberUnderflow,
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			t.Parallel()
			ok, err := testcase.tx.Validate()
			assert.False(t, ok)
			require.ErrorIs(t, err, testcase.expectedErr)
			require.ErrorIs(t, err, testcase.expectedWrap)
		})
	}
}

func TestLoanBrokerSet_BinaryCodecRoundTrip(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name string
		tx   *LoanBrokerSet
	}{
		{
			name: "pass - create private broker with DomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.SetLoanBrokerPrivateFlag()
				tx.DomainID = types.DomainID(loanBrokerSetTestDomainID)
			}),
		},
		{
			name: "pass - modify broker clearing DomainID",
			tx: validLoanBrokerSet(func(tx *LoanBrokerSet) {
				tx.LoanBrokerID = new(types.LoanBrokerID(loanBrokerSetTestLoanBrokerID))
				tx.DomainID = types.DomainID(loanBrokerSetTestZeroDomainID)
			}),
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			t.Parallel()
			ok, err := testcase.tx.Validate()
			require.NoError(t, err)
			require.True(t, ok)

			flat := testcase.tx.Flatten()
			encoded, err := binarycodec.Encode(flat)
			require.NoError(t, err)

			decoded, err := binarycodec.Decode(encoded)
			require.NoError(t, err)
			assert.Equal(t, flat, FlatTransaction(decoded))
		})
	}
}
