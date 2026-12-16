package transaction

import (
	"strings"
	"testing"

	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVaultSet_TxType(t *testing.T) {
	tx := &VaultSet{}
	assert.Equal(t, VaultSetTx, tx.TxType())
}

func TestVaultSet_Flatten(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *VaultSet
		expected FlatTransaction
	}{
		{
			name: "pass - empty",
			tx:   &VaultSet{},
			expected: FlatTransaction{
				"TransactionType": VaultSetTx.String(),
				"VaultID":         "",
			},
		},
		{
			name: "pass - complete",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:            "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					Fee:                1000000,
					Sequence:           1,
					LastLedgerSequence: 3000000,
				},
				VaultID: types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
			},
			expected: FlatTransaction{
				"TransactionType":    VaultSetTx.String(),
				"Account":            "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
				"Fee":                "1000000",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(3000000),
				"VaultID":            "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
			},
		},
		{
			name: "pass - preserves explicit empty string pointers",
			tx: &VaultSet{
				VaultID:       types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				Data:          new(types.Data("")),
				AssetsMaximum: new(types.XRPLNumber("")),
				DomainID:      new(""),
			},
			expected: FlatTransaction{
				"TransactionType": VaultSetTx.String(),
				"VaultID":         "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"Data":            "",
				"AssetsMaximum":   "",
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

// This checks the clear sentinel sent to the server, not on-ledger permissions.
func TestVaultSet_DomainClearingSentinel(t *testing.T) {
	zero := strings.Repeat("0", 64)
	tx := VaultSet{
		BaseTx:   BaseTx{Account: "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es", TransactionType: VaultSetTx},
		VaultID:  types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
		DomainID: new(zero),
	}
	ok, err := tx.Validate()
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, zero, tx.Flatten()["DomainID"])
}

func TestVaultSet_Validate(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *VaultSet
		expected error
	}{
		{
			name: "fail - base tx invalid",
			tx: &VaultSet{
				BaseTx: BaseTx{
					TransactionType: VaultSetTx,
				},
			},
			expected: ErrInvalidAccount,
		},
		{
			name: "fail - VaultID required",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID: types.Hash256(""),
			},
			expected: ErrVaultSetVaultIDRequired,
		},
		{
			name: "fail - VaultID invalid",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID: types.Hash256("INVALIDID"),
			},
			expected: ErrVaultSetVaultIDInvalid,
		},
		{
			name: "fail - VaultID all zeros",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID:       types.Hash256(strings.Repeat("0", 64)),
				AssetsMaximum: new(types.XRPLNumber("0")),
			},
			expected: ErrVaultSetVaultIDInvalid,
		},
		{
			name: "fail - empty Data pointer",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID: types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				Data:    new(types.Data("")),
			},
			expected: ErrVaultSetDataInvalid,
		},
		{
			name: "fail - odd-length Data",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID: types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				Data:    new(types.Data("ABC")),
			},
			expected: ErrVaultSetDataInvalid,
		},
		{
			name: "fail - Data not hex",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID: types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				Data:    func() *types.Data { v := types.Data("zznothex"); return &v }(),
			},
			expected: ErrVaultSetDataInvalid,
		},
		{
			name: "fail - Data too large (> 256 bytes)",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID: types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				Data:    func() *types.Data { v := types.Data(strings.Repeat("AB", 257)); return &v }(),
			},
			expected: ErrVaultSetDataInvalid,
		},
		{
			name: "fail - AssetsMaximum invalid",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID:       types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				AssetsMaximum: new(types.XRPLNumber("notanumber")),
			},
			expected: ErrVaultSetAssetsMaximumInvalid,
		},
		{
			name: "fail - AssetsMaximum non-canonical STNumber",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID:       types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				AssetsMaximum: new(types.XRPLNumber(".5")),
			},
			expected: ErrVaultSetAssetsMaximumInvalid,
		},
		{
			name: "fail - AssetsMaximum negative",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID:       types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				AssetsMaximum: new(types.XRPLNumber("-1")),
			},
			expected: ErrVaultSetAssetsMaximumInvalid,
		},
		{
			name: "pass - AssetsMaximum zero",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID:       types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				AssetsMaximum: new(types.XRPLNumber("0")),
			},
			expected: nil,
		},
		{
			name: "fail - empty AssetsMaximum pointer",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID:       types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				AssetsMaximum: new(types.XRPLNumber("")),
			},
			expected: ErrVaultSetAssetsMaximumInvalid,
		},
		{
			name: "fail - no fields to update",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID: types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
			},
			expected: ErrVaultSetEmptyUpdate,
		},
		{
			name: "pass - complete with Data",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID: types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				Data:    new(types.Data("DEADBEEF")),
			},
			expected: nil,
		},
		{
			name: "fail - empty DomainID pointer",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID:  types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				DomainID: new(""),
			},
			expected: ErrVaultSetDomainIDInvalid,
		},
		{
			name: "fail - DomainID invalid (too short)",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID:  types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				DomainID: func() *string { v := "TOOSHORT"; return &v }(),
			},
			expected: ErrVaultSetDomainIDInvalid,
		},
		{
			name: "pass - with valid DomainID",
			tx: &VaultSet{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultSetTx,
				},
				VaultID:  types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
				DomainID: func() *string { v := "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"; return &v }(),
			},
			expected: nil,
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

	t.Run("fail - AssetsMaximum parse error wraps underlying cause", func(t *testing.T) {
		tx := &VaultSet{
			BaseTx: BaseTx{
				Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
				TransactionType: VaultSetTx,
			},
			VaultID:       types.Hash256("B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"),
			AssetsMaximum: new(types.XRPLNumber("1e-40000")),
		}
		ok, err := tx.Validate()
		require.False(t, ok)
		require.ErrorIs(t, err, ErrVaultSetAssetsMaximumInvalid)
		require.ErrorIs(t, err, bctypes.ErrNumberUnderflow)
	})
}
