package transaction

import (
	"strings"
	"testing"

	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVaultCreate_TxType(t *testing.T) {
	tx := &VaultCreate{}
	assert.Equal(t, VaultCreateTx, tx.TxType())
}

func TestVaultCreate_Flatten(t *testing.T) {
	testcases := []struct {
		name     string
		tx       *VaultCreate
		expected FlatTransaction
	}{
		{
			name: "pass - empty",
			tx:   &VaultCreate{},
			expected: FlatTransaction{
				"TransactionType": VaultCreateTx.String(),
			},
		},
		{
			name: "pass - explicit empty string pointers preserved",
			tx: &VaultCreate{
				Data:            new(types.Data("")),
				AssetsMaximum:   new(types.XRPLNumber("")),
				MPTokenMetadata: new(""),
				DomainID:        new(""),
			},
			expected: FlatTransaction{
				"TransactionType": VaultCreateTx.String(),
				"Data":            "",
				"AssetsMaximum":   "",
				"MPTokenMetadata": "",
				"DomainID":        "",
			},
		},
		{
			name: "pass - with XRP asset",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:            "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					Fee:                1000000,
					Sequence:           1,
					LastLedgerSequence: 3000000,
				},
				Asset: ledger.Asset{Currency: "XRP"},
			},
			expected: FlatTransaction{
				"TransactionType":    VaultCreateTx.String(),
				"Account":            "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
				"Fee":                "1000000",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(3000000),
				"Asset":              map[string]any{"currency": "XRP"},
			},
		},
		{
			name: "pass - with optional fields",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account: "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
				},
				Asset: ledger.Asset{
					Currency: "USD",
					Issuer:   "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb",
				},
				AssetsMaximum:    func() *types.XRPLNumber { v := types.XRPLNumber("1000000"); return &v }(),
				WithdrawalPolicy: func() *types.VaultWithdrawalPolicy { v := types.VaultStrategyFirstComeFirstServe; return &v }(),
			},
			expected: FlatTransaction{
				"TransactionType":  VaultCreateTx.String(),
				"Account":          "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
				"Asset":            map[string]any{"currency": "USD", "issuer": "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb"},
				"AssetsMaximum":    "1000000",
				"WithdrawalPolicy": types.VaultStrategyFirstComeFirstServe.Value(),
			},
		},
		{
			name: "pass - with Scale, Data, DomainID and MPTokenMetadata",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account: "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					Flags:   TfVaultPrivate,
				},
				Asset: ledger.Asset{
					Currency: "USD",
					Issuer:   "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb",
				},
				Scale:           func() *uint8 { v := uint8(6); return &v }(),
				Data:            func() *types.Data { v := types.Data("DEADBEEF"); return &v }(),
				DomainID:        func() *string { v := "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"; return &v }(),
				MPTokenMetadata: func() *string { v := "AABBCCDD"; return &v }(),
			},
			expected: FlatTransaction{
				"TransactionType": VaultCreateTx.String(),
				"Account":         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
				"Flags":           TfVaultPrivate,
				"Asset":           map[string]any{"currency": "USD", "issuer": "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb"},
				"Scale":           uint8(6),
				"Data":            "DEADBEEF",
				"DomainID":        "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
				"MPTokenMetadata": "AABBCCDD",
			},
		},
		{
			name: "pass - with MPT asset",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account: "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
				},
				Asset: ledger.Asset{
					MPTIssuanceID: "983F536DBB46D5BBF43A0B5890576874EE1CF48CE31CA508A529EC17CD1A90EF",
				},
			},
			expected: FlatTransaction{
				"TransactionType": VaultCreateTx.String(),
				"Account":         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
				"Asset":           map[string]any{"mpt_issuance_id": "983F536DBB46D5BBF43A0B5890576874EE1CF48CE31CA508A529EC17CD1A90EF"},
			},
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			assert.Equal(t, testcase.expected, testcase.tx.Flatten())
		})
	}
}

func TestVaultCreate_Validate(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name     string
		tx       *VaultCreate
		expected error
	}{
		{
			name: "fail - base tx invalid",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					TransactionType: VaultCreateTx,
				},
			},
			expected: ErrInvalidAccount,
		},
		{
			name: "fail - Asset required",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
			},
			expected: ErrVaultCreateAssetRequired,
		},
		{
			name: "pass - MPT asset",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{
					MPTIssuanceID: "983F536DBB46D5BBF43A0B5890576874EE1CF48CE31CA508A529EC17CD1A90EF",
				},
			},
			expected: nil,
		},
		{
			name: "pass - IOU asset",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{
					Currency: "USD",
					Issuer:   "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb",
				},
			},
			expected: nil,
		},
		{
			name: "fail - AssetsMaximum invalid",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "XRP"},
				AssetsMaximum: new(types.XRPLNumber("notanumber")),
			},
			expected: ErrVaultCreateAssetsMaximumInvalid,
		},
		{
			name: "fail - AssetsMaximum non-canonical STNumber whitespace",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "XRP"},
				AssetsMaximum: new(types.XRPLNumber(" 2 ")),
			},
			expected: ErrVaultCreateAssetsMaximumInvalid,
		},
		{
			name: "fail - AssetsMaximum STNumber underflow",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "XRP"},
				AssetsMaximum: new(types.XRPLNumber("1e-40000")),
			},
			expected: ErrVaultCreateAssetsMaximumInvalid,
		},
		{
			name: "fail - AssetsMaximum negative",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "XRP"},
				AssetsMaximum: new(types.XRPLNumber("-1")),
			},
			expected: ErrVaultCreateAssetsMaximumInvalid,
		},
		{
			name: "pass - AssetsMaximum zero",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "XRP"},
				AssetsMaximum: new(types.XRPLNumber("0")),
			},
			expected: nil,
		},
		{
			name: "fail - empty AssetsMaximum pointer",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "XRP"},
				AssetsMaximum: new(types.XRPLNumber("")),
			},
			expected: ErrVaultCreateAssetsMaximumInvalid,
		},
		{
			name: "pass - XRP AssetsMaximum at kMaxNativeN",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "XRP"},
				AssetsMaximum: new(types.XRPLNumber("100000000000000000")),
			},
			expected: nil,
		},
		{
			name: "pass - XRP AssetsMaximum ties-to-even at kMaxNativeN.5",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "XRP"},
				AssetsMaximum: new(types.XRPLNumber("100000000000000000.5")),
			},
			expected: nil,
		},
		{
			name: "fail - XRP AssetsMaximum rounds above kMaxNativeN",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "XRP"},
				AssetsMaximum: new(types.XRPLNumber("100000000000000000.6")),
			},
			expected: ErrVaultCreateAssetsMaximumInvalid,
		},
		{
			name: "fail - XRP AssetsMaximum far out of range (1e30)",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "XRP"},
				AssetsMaximum: new(types.XRPLNumber("1e30")),
			},
			expected: ErrVaultCreateAssetsMaximumInvalid,
		},
		{
			name: "pass - MPT AssetsMaximum at MaxMPTAmount",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{MPTIssuanceID: "000000010000000000000000000000000000000000000001"},
				AssetsMaximum: new(types.XRPLNumber("9223372036854775807")),
			},
			expected: nil,
		},
		{
			name: "fail - MPT AssetsMaximum above MaxMPTAmount",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{MPTIssuanceID: "000000010000000000000000000000000000000000000001"},
				AssetsMaximum: new(types.XRPLNumber("9223372036854775810")),
			},
			expected: ErrVaultCreateAssetsMaximumInvalid,
		},
		{
			name: "pass - IOU AssetsMaximum at max IOU bound",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "USD", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"},
				AssetsMaximum: new(types.XRPLNumber("9999999999999999e80")),
			},
			expected: nil,
		},
		{
			name: "pass - IOU AssetsMaximum rounds down below overflow threshold",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "USD", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"},
				AssetsMaximum: new(types.XRPLNumber("9999999999999999.49e80")),
			},
			expected: nil,
		},
		{
			name: "fail - IOU AssetsMaximum ties-to-even rounds above max exponent",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "USD", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"},
				AssetsMaximum: new(types.XRPLNumber("9999999999999999.5e80")),
			},
			expected: ErrVaultCreateAssetsMaximumInvalid,
		},
		{
			name: "pass - IOU AssetsMaximum sub-min exponent underflows cleanly to zero",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:         ledger.Asset{Currency: "USD", Issuer: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"},
				AssetsMaximum: new(types.XRPLNumber("1e-200")),
			},
			expected: nil,
		},
		{
			name: "fail - Data not hex",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{Currency: "XRP"},
				Data:  func() *types.Data { v := types.Data("zznothex"); return &v }(),
			},
			expected: ErrVaultCreateDataInvalid,
		},
		{
			name: "fail - Data odd-length hex",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{Currency: "XRP"},
				Data:  func() *types.Data { v := types.Data("A"); return &v }(),
			},
			expected: ErrVaultCreateDataInvalid,
		},
		{
			name: "fail - empty Data",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{Currency: "XRP"},
				Data:  new(types.Data("")),
			},
			expected: ErrVaultCreateDataInvalid,
		},
		{
			name: "pass - Data at 256-byte limit",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{Currency: "XRP"},
				Data:  func() *types.Data { v := types.Data(strings.Repeat("AB", 256)); return &v }(),
			},
			expected: nil,
		},
		{
			name: "pass - mixed-case Data",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{Currency: "XRP"},
				Data:  func() *types.Data { v := types.Data("aB12"); return &v }(),
			},
			expected: nil,
		},
		{
			name: "fail - Data too large (> 256 bytes)",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{Currency: "XRP"},
				Data:  func() *types.Data { v := types.Data(strings.Repeat("AB", 257)); return &v }(),
			},
			expected: ErrVaultCreateDataInvalid,
		},
		{
			name: "pass - valid Data",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{Currency: "XRP"},
				Data:  func() *types.Data { v := types.Data("DEADBEEF"); return &v }(),
			},
			expected: nil,
		},
		{
			name: "fail - empty MPTokenMetadata pointer",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:           ledger.Asset{Currency: "XRP"},
				MPTokenMetadata: new(""),
			},
			expected: ErrVaultCreateMPTokenMetadataInvalid,
		},
		{
			name: "fail - odd-length MPTokenMetadata",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:           ledger.Asset{Currency: "XRP"},
				MPTokenMetadata: new("ABC"),
			},
			expected: ErrVaultCreateMPTokenMetadataInvalid,
		},
		{
			name: "fail - empty DomainID pointer",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
					Flags:           TfVaultPrivate,
				},
				Asset:    ledger.Asset{Currency: "XRP"},
				DomainID: new(""),
			},
			expected: ErrVaultCreateDomainIDInvalid,
		},
		{
			name: "fail - MPTokenMetadata not hex",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:           ledger.Asset{Currency: "XRP"},
				MPTokenMetadata: func() *string { v := "zznothex"; return &v }(),
			},
			expected: ErrVaultCreateMPTokenMetadataInvalid,
		},
		{
			name: "fail - MPTokenMetadata too large (> 1024 bytes)",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:           ledger.Asset{Currency: "XRP"},
				MPTokenMetadata: func() *string { v := strings.Repeat("AB", 1025); return &v }(),
			},
			expected: ErrVaultCreateMPTokenMetadataInvalid,
		},
		{
			name: "pass - valid MPTokenMetadata",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:           ledger.Asset{Currency: "XRP"},
				MPTokenMetadata: func() *string { v := "AABBCCDD"; return &v }(),
			},
			expected: nil,
		},
		{
			name: "fail - Scale requires IOU asset (MPT)",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{
					MPTIssuanceID: "983F536DBB46D5BBF43A0B5890576874EE1CF48CE31CA508A529EC17CD1A90EF",
				},
				Scale: func() *uint8 { v := uint8(5); return &v }(),
			},
			expected: ErrVaultCreateScaleRequiresIOU,
		},
		{
			name: "pass - IOU asset with Scale 0",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{
					Currency: "USD",
					Issuer:   "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb",
				},
				Scale: func() *uint8 { v := uint8(0); return &v }(),
			},
			expected: nil,
		},
		{
			name: "pass - IOU asset with Scale 18",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{
					Currency: "USD",
					Issuer:   "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb",
				},
				Scale: func() *uint8 { v := uint8(18); return &v }(),
			},
			expected: nil,
		},
		{
			name: "pass - IOU asset with Scale 10",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{
					Currency: "USD",
					Issuer:   "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb",
				},
				Scale: func() *uint8 { v := uint8(10); return &v }(),
			},
			expected: nil,
		},
		{
			name: "pass - IOU asset without Scale",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{
					Currency: "USD",
					Issuer:   "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb",
				},
			},
			expected: nil,
		},
		{
			name: "fail - Scale invalid (> 18)",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{
					Currency: "USD",
					Issuer:   "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb",
				},
				Scale: func() *uint8 { v := uint8(19); return &v }(),
			},
			expected: ErrVaultCreateScaleInvalid,
		},
		{
			name: "fail - Scale requires IOU asset",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{Currency: "XRP"},
				Scale: func() *uint8 { v := uint8(6); return &v }(),
			},
			expected: ErrVaultCreateScaleRequiresIOU,
		},
		{
			name: "fail - DomainID requires TfVaultPrivate flag",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:    ledger.Asset{Currency: "XRP"},
				DomainID: func() *string { v := "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"; return &v }(),
			},
			expected: ErrVaultCreateDomainIDRequiresPrivateFlag,
		},
		{
			name: "pass - XRP asset",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{Currency: "XRP"},
			},
			expected: nil,
		},
		{
			name: "pass - IOU asset with Scale",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{
					Currency: "USD",
					Issuer:   "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb",
				},
				Scale: func() *uint8 { v := uint8(6); return &v }(),
			},
			expected: nil,
		},
		{
			name: "pass - with TfVaultPrivate and DomainID",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
					Flags:           TfVaultPrivate,
				},
				Asset:    ledger.Asset{Currency: "XRP"},
				DomainID: func() *string { v := "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"; return &v }(),
			},
			expected: nil,
		},
		{
			name: "fail - zero DomainID",
			tx: &VaultCreate{
				BaseTx:   BaseTx{Account: "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es", TransactionType: VaultCreateTx, Flags: TfVaultPrivate},
				Asset:    ledger.Asset{Currency: "XRP"},
				DomainID: new(strings.Repeat("0", 64)),
			},
			expected: ErrVaultCreateDomainIDInvalid,
		},
		{
			name: "fail - DomainID invalid (too short)",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
					Flags:           TfVaultPrivate,
				},
				Asset:    ledger.Asset{Currency: "XRP"},
				DomainID: func() *string { v := "TOOSHORT"; return &v }(),
			},
			expected: ErrVaultCreateDomainIDInvalid,
		},
		{
			name: "pass - WithdrawalPolicy first come, first served",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:            ledger.Asset{Currency: "XRP"},
				WithdrawalPolicy: new(types.VaultStrategyFirstComeFirstServe),
			},
			expected: nil,
		},
		{
			name: "fail - WithdrawalPolicy explicit zero",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:            ledger.Asset{Currency: "XRP"},
				WithdrawalPolicy: new(types.VaultWithdrawalPolicy(0)),
			},
			expected: ErrVaultCreateWithdrawalPolicyInvalid,
		},
		{
			name: "fail - WithdrawalPolicy unknown",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:            ledger.Asset{Currency: "XRP"},
				WithdrawalPolicy: new(types.VaultWithdrawalPolicy(2)),
			},
			expected: ErrVaultCreateWithdrawalPolicyInvalid,
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			t.Parallel()
			ok, err := testcase.tx.Validate()
			assert.Equal(t, testcase.expected == nil, ok)
			if testcase.expected != nil {
				assert.ErrorIs(t, err, testcase.expected)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestVaultCreate_ValidateErrorIncludesValue(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name        string
		tx          *VaultCreate
		expectedErr error
		contains    string
	}{
		{
			name: "WithdrawalPolicy explicit zero",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:            ledger.Asset{Currency: "XRP"},
				WithdrawalPolicy: new(types.VaultWithdrawalPolicy(0)),
			},
			expectedErr: ErrVaultCreateWithdrawalPolicyInvalid,
			contains:    "got 0",
		},
		{
			name: "WithdrawalPolicy unknown",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:            ledger.Asset{Currency: "XRP"},
				WithdrawalPolicy: new(types.VaultWithdrawalPolicy(2)),
			},
			expectedErr: ErrVaultCreateWithdrawalPolicyInvalid,
			contains:    "got 2",
		},
		{
			name: "Scale out of range",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset: ledger.Asset{
					Currency: "USD",
					Issuer:   "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb",
				},
				Scale: new(uint8(19)),
			},
			expectedErr: ErrVaultCreateScaleInvalid,
			contains:    "got 19",
		},
		{
			name: "VaultKind unknown",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:     ledger.Asset{Currency: "XRP"},
				VaultKind: new(types.VaultKind(2)),
			},
			expectedErr: ErrVaultCreateKindInvalid,
			contains:    "got 2",
		},
		{
			name: "InvestmentPeriod below minimum",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:            ledger.Asset{Currency: "XRP"},
				VaultKind:        new(types.VaultKindClosed),
				SubscriptionDate: new(uint32(1000)),
				RedemptionDate:   new(uint32(1179)),
			},
			expectedErr: ErrVaultCreateInvestmentPeriodInvalid,
			contains:    "got 179 seconds",
		},
		{
			name: "InvestmentPeriod reversed dates",
			tx: &VaultCreate{
				BaseTx: BaseTx{
					Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
					TransactionType: VaultCreateTx,
				},
				Asset:            ledger.Asset{Currency: "XRP"},
				VaultKind:        new(types.VaultKindClosed),
				SubscriptionDate: new(uint32(1000)),
				RedemptionDate:   new(uint32(999)),
			},
			expectedErr: ErrVaultCreateInvestmentPeriodInvalid,
			contains:    "redemption date 999 precedes subscription date 1000",
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			t.Parallel()
			ok, err := testcase.tx.Validate()
			assert.False(t, ok)
			require.ErrorIs(t, err, testcase.expectedErr)
			assert.ErrorContains(t, err, testcase.contains)
		})
	}

	t.Run("AssetsMaximum parse error wraps underlying cause", func(t *testing.T) {
		tx := &VaultCreate{
			BaseTx: BaseTx{
				Account:         "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
				TransactionType: VaultCreateTx,
			},
			Asset:         ledger.Asset{Currency: "XRP"},
			AssetsMaximum: new(types.XRPLNumber("1e-40000")),
		}
		ok, err := tx.Validate()
		require.False(t, ok)
		require.ErrorIs(t, err, ErrVaultCreateAssetsMaximumInvalid)
		require.ErrorIs(t, err, bctypes.ErrNumberUnderflow)
	})
}
