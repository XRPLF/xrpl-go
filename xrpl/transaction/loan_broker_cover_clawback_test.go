package transaction

import (
	"strings"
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
			expected: ErrLoanBrokerCoverClawbackLoanBrokerIDInvalid,
		},
		{
			name: "fail - LoanBrokerID empty string with valid distinct IOU Amount",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.LoanBrokerID = new(types.LoanBrokerID(""))
				tx.Amount = types.IssuedCurrencyAmount{
					Issuer:   types.Address("rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5"),
					Currency: "FOO",
					Value:    "10",
				}
			}),
			expected: ErrLoanBrokerCoverClawbackLoanBrokerIDInvalid,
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
			name: "fail - issued currency Amount non-numeric",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.Amount = types.IssuedCurrencyAmount{
					Issuer:   types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"),
					Currency: "FOO",
					Value:    "foo",
				}
			}),
			expected: ErrInvalidTokenValue,
		},
		{
			name: "fail - issued currency Amount overflowing exponent",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.Amount = types.IssuedCurrencyAmount{
					Issuer:   types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"),
					Currency: "FOO",
					Value:    "1e500",
				}
			}),
			expected: ErrInvalidTokenValue,
		},
		{
			name: "fail - issued currency Amount 17 significant digits",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.Amount = types.IssuedCurrencyAmount{
					Issuer:   types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"),
					Currency: "FOO",
					Value:    "12345678901234567",
				}
			}),
			expected: ErrInvalidTokenValue,
		},
		{
			name: "fail - issued currency Amount invalid issuer with LoanBrokerID",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.Amount = types.IssuedCurrencyAmount{
					Issuer:   types.Address("not-an-address"),
					Currency: "FOO",
					Value:    "10",
				}
			}),
			expected: ErrInvalidIssuer,
		},
		{
			name: "fail - MPT Amount decimal value",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.Amount = types.MPTCurrencyAmount{
					MPTIssuanceID: "00002403C84A0A28E0190E208E982C352BBD5006600555CF",
					Value:         "1.5",
				}
			}),
			expected: ErrInvalidMPTValue,
		},
		{
			name: "fail - MPT Amount scientific notation",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.Amount = types.MPTCurrencyAmount{
					MPTIssuanceID: "00002403C84A0A28E0190E208E982C352BBD5006600555CF",
					Value:         "1e20",
				}
			}),
			expected: ErrInvalidMPTValue,
		},
		{
			name: "fail - MPT Amount exceeds max int64",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.Amount = types.MPTCurrencyAmount{
					MPTIssuanceID: "00002403C84A0A28E0190E208E982C352BBD5006600555CF",
					Value:         "9223372036854775808",
				}
			}),
			expected: ErrInvalidMPTValue,
		},
		{
			name: "fail - MPT Amount short issuance ID",
			tx: validLoanBrokerCoverClawback(func(tx *LoanBrokerCoverClawback) {
				tx.Amount = types.MPTCurrencyAmount{
					MPTIssuanceID: "AA",
					Value:         "10",
				}
			}),
			expected: ErrInvalidMPTIssuanceID,
		},
		{
			name:     "pass - complete",
			tx:       validLoanBrokerCoverClawback(),
			expected: nil,
		},
		{
			name: "pass - with Amount only (distinct pseudo-account issuer)",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				LoanBrokerID: nil,
				Amount: types.IssuedCurrencyAmount{
					Issuer:   types.Address("rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5"),
					Currency: "FOO",
					Value:    "0",
				},
			},
			expected: nil,
		},
		{
			name: "pass - MPT Amount with LoanBrokerID",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				LoanBrokerID: new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430")),
				Amount: types.MPTCurrencyAmount{
					MPTIssuanceID: "000004C463C52827307480341125DA0577DEFC38405B0E3E",
					Value:         "100",
				},
			},
			expected: nil,
		},
		{
			name: "fail - zero LoanBrokerID",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				LoanBrokerID: new(types.LoanBrokerID(strings.Repeat("0", 64))),
			},
			expected: ErrLoanBrokerCoverClawbackLoanBrokerIDInvalid,
		},
		{
			name: "fail - MPT Amount without LoanBrokerID",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				Amount: types.MPTCurrencyAmount{
					MPTIssuanceID: "000004C463C52827307480341125DA0577DEFC38405B0E3E",
					Value:         "100",
				},
			},
			expected: ErrLoanBrokerCoverClawbackMPTRequiresLoanBrokerID,
		},
		{
			name: "fail - issued currency Amount with issuer equal to Account and no LoanBrokerID",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				Amount: types.IssuedCurrencyAmount{
					Issuer:   types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"),
					Currency: "FOO",
					Value:    "10",
				},
			},
			expected: ErrLoanBrokerCoverClawbackSameAccount,
		},
		{
			name: "fail - issued currency Amount with issuer ACCOUNT_ZERO and no LoanBrokerID",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				Amount: types.IssuedCurrencyAmount{
					Issuer:   types.Address("rrrrrrrrrrrrrrrrrrrrrhoLvTp"),
					Currency: "FOO",
					Value:    "10",
				},
			},
			expected: ErrLoanBrokerCoverClawbackIssuerZero,
		},
		{
			name: "fail - pointer MPT Amount without LoanBrokerID",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				Amount: &types.MPTCurrencyAmount{
					MPTIssuanceID: "000004C463C52827307480341125DA0577DEFC38405B0E3E",
					Value:         "100",
				},
			},
			expected: ErrLoanBrokerCoverClawbackMPTRequiresLoanBrokerID,
		},
		{
			name: "fail - pointer issued currency Amount with issuer equal to Account and no LoanBrokerID",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				Amount: &types.IssuedCurrencyAmount{
					Issuer:   types.Address("rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds"),
					Currency: "FOO",
					Value:    "10",
				},
			},
			expected: ErrLoanBrokerCoverClawbackSameAccount,
		},
		{
			name: "fail - pointer issued currency Amount with issuer ACCOUNT_ZERO and no LoanBrokerID",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				Amount: &types.IssuedCurrencyAmount{
					Issuer:   types.Address("rrrrrrrrrrrrrrrrrrrrrhoLvTp"),
					Currency: "FOO",
					Value:    "10",
				},
			},
			expected: ErrLoanBrokerCoverClawbackIssuerZero,
		},
		{
			name: "fail - typed nil IssuedCurrencyAmount pointer",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				LoanBrokerID: new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430")),
				Amount:       (*types.IssuedCurrencyAmount)(nil),
			},
			expected: ErrLoanBrokerCoverClawbackAmountInvalidType,
		},
		{
			name: "fail - typed nil MPTCurrencyAmount pointer",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				LoanBrokerID: new(types.LoanBrokerID("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430")),
				Amount:       (*types.MPTCurrencyAmount)(nil),
			},
			expected: ErrLoanBrokerCoverClawbackAmountInvalidType,
		},
		{
			name: "pass - pointer issued currency Amount with distinct pseudo-account issuer",
			tx: &LoanBrokerCoverClawback{
				BaseTx: BaseTx{
					Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
					TransactionType: LoanBrokerCoverClawbackTx,
				},
				Amount: &types.IssuedCurrencyAmount{
					Issuer:   types.Address("rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5"),
					Currency: "FOO",
					Value:    "10",
				},
			},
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

	t.Run("fail - zero issuer wraps ErrInvalidIssuer and ErrZeroAccountID", func(t *testing.T) {
		tx := &LoanBrokerCoverClawback{
			BaseTx: BaseTx{
				Account:         "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
				TransactionType: LoanBrokerCoverClawbackTx,
			},
			Amount: types.IssuedCurrencyAmount{
				Issuer:   types.Address("rrrrrrrrrrrrrrrrrrrrrhoLvTp"),
				Currency: "FOO",
				Value:    "10",
			},
		}
		ok, err := tx.Validate()
		require.False(t, ok)
		require.ErrorIs(t, err, ErrLoanBrokerCoverClawbackIssuerZero)
		require.ErrorIs(t, err, ErrInvalidIssuer)
		require.ErrorIs(t, err, ErrZeroAccountID)
	})
}
