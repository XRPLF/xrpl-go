package transaction

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccountSetTfFlags(t *testing.T) {
	tests := []struct {
		name     string
		setter   func(*AccountSet)
		expected uint32
	}{
		{
			name: "pass - SetRequireDestTag",
			setter: func(s *AccountSet) {
				s.SetRequireDestTag()
			},
			expected: TfRequireDestTag,
		},
		{
			name: "pass - SetRequireAuth",
			setter: func(s *AccountSet) {
				s.SetRequireAuth()
			},
			expected: TfRequireAuth,
		},
		{
			name: "pass - SetDisallowXRP",
			setter: func(s *AccountSet) {
				s.SetDisallowXRP()
			},
			expected: TfDisallowXRP,
		},
		{
			name: "pass - SetOptionalDestTag",
			setter: func(s *AccountSet) {
				s.SetOptionalDestTag()
			},
			expected: TfOptionalDestTag,
		},
		{
			name: "pass - SetRequireDestTag and SetRequireAuth",
			setter: func(s *AccountSet) {
				s.SetRequireDestTag()
				s.SetRequireAuth()
			},
			expected: TfRequireDestTag | TfRequireAuth,
		},
		{
			name: "pass - SetDisallowXRP and SetOptionalDestTag",
			setter: func(s *AccountSet) {
				s.SetDisallowXRP()
				s.SetOptionalDestTag()
			},
			expected: TfDisallowXRP | TfOptionalDestTag,
		},
		{
			name: "pass - SetRequireDestTag, SetRequireAuth, and SetDisallowXRP",
			setter: func(s *AccountSet) {
				s.SetRequireDestTag()
				s.SetRequireAuth()
				s.SetDisallowXRP()
			},
			expected: TfRequireDestTag | TfRequireAuth | TfDisallowXRP,
		},
		{
			name: "pass - All flags",
			setter: func(s *AccountSet) {
				s.SetRequireDestTag()
				s.SetRequireAuth()
				s.SetDisallowXRP()
				s.SetOptionalDestTag()
				s.SetOptionalAuth()
				s.SetAllowXRP()
			},
			expected: TfRequireDestTag | TfRequireAuth | TfDisallowXRP | TfOptionalDestTag | TfOptionalAuth | TfAllowXRP,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &AccountSet{}
			tt.setter(s)
			if s.Flags != tt.expected {
				t.Errorf("Expected Flags to be %d, got %d", tt.expected, s.Flags)
			}
		})
	}
}

func TestAccountSetAsfFlags(t *testing.T) {
	tests := []struct {
		name     string
		setter   func(*AccountSet)
		expected uint32
	}{
		{
			name: "pass - SetAsfRequireDest",
			setter: func(s *AccountSet) {
				s.SetAsfRequireDest()
			},
			expected: AsfRequireDest,
		},
		{
			name: "pass - SetAsfRequireAuth",
			setter: func(s *AccountSet) {
				s.SetAsfRequireAuth()
			},
			expected: AsfRequireAuth,
		},
		{
			name: "pass - SetAsfDisallowXRP",
			setter: func(s *AccountSet) {
				s.SetAsfDisallowXRP()
			},
			expected: AsfDisallowXRP,
		},
		{
			name: "pass - SetAsfDisableMaster",
			setter: func(s *AccountSet) {
				s.SetAsfDisableMaster()
			},
			expected: AsfDisableMaster,
		},
		{
			name: "pass - SetAsfAccountTxnID",
			setter: func(s *AccountSet) {
				s.SetAsfAccountTxnID()
			},
			expected: AsfAccountTxnID,
		},
		{
			name: "pass - SetAsfNoFreeze",
			setter: func(s *AccountSet) {
				s.SetAsfNoFreeze()
			},
			expected: AsfNoFreeze,
		},
		{
			name: "pass - SetAsfGlobalFreeze",
			setter: func(s *AccountSet) {
				s.SetAsfGlobalFreeze()
			},
			expected: AsfGlobalFreeze,
		},
		{
			name: "pass - SetAsfDefaultRipple",
			setter: func(s *AccountSet) {
				s.SetAsfDefaultRipple()
			},
			expected: AsfDefaultRipple,
		},
		{
			name: "pass - SetAsfDepositAuth",
			setter: func(s *AccountSet) {
				s.SetAsfDepositAuth()
			},
			expected: AsfDepositAuth,
		},
		{
			name: "pass - SetAsfAuthorizedNFTokenMinter",
			setter: func(s *AccountSet) {
				s.SetAsfAuthorizedNFTokenMinter()
			},
			expected: AsfAuthorizedNFTokenMinter,
		},
		{
			name: "pass - SetAsfDisallowIncomingNFTokenOffer",
			setter: func(s *AccountSet) {
				s.SetAsfDisallowIncomingNFTokenOffer()
			},
			expected: AsfDisallowIncomingNFTokenOffer,
		},
		{
			name: "pass - SetAsfDisallowIncomingCheck",
			setter: func(s *AccountSet) {
				s.SetAsfDisallowIncomingCheck()
			},
			expected: AsfDisallowIncomingCheck,
		},
		{
			name: "pass - SetAsfDisallowIncomingPayChan",
			setter: func(s *AccountSet) {
				s.SetAsfDisallowIncomingPayChan()
			},
			expected: AsfDisallowIncomingPayChan,
		},
		{
			name: "pass - SetAsfDisallowIncomingTrustLine",
			setter: func(s *AccountSet) {
				s.SetAsfDisallowIncomingTrustLine()
			},
			expected: AsfDisallowIncomingTrustLine,
		},
		{
			name: "pass - SetAsfAllowTrustLineClawback",
			setter: func(s *AccountSet) {
				s.SetAsfAllowTrustLineClawback()
			},
			expected: AsfAllowTrustLineClawback,
		},
		{
			name: "pass - SetAsfAllowTrustLineLocking",
			setter: func(s *AccountSet) {
				s.SetAsfAllowTrustLineLocking()
			},
			expected: AsfAllowTrustLineLocking,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &AccountSet{}
			tt.setter(s)
			if s.SetFlag != tt.expected {
				t.Errorf("Expected Flags to be %d, got %d", tt.expected, s.Flags)
			}
		})
	}
}

func TestAccountClearAsfFlags(t *testing.T) {
	tests := []struct {
		name     string
		setter   func(*AccountSet)
		expected uint32
	}{
		{
			name: "pass - ClearAsfRequireDest",
			setter: func(s *AccountSet) {
				s.ClearAsfRequireDest()
			},
			expected: AsfRequireDest,
		},
		{
			name: "pass - ClearAsfRequireAuth",
			setter: func(s *AccountSet) {
				s.ClearAsfRequireAuth()
			},
			expected: AsfRequireAuth,
		},
		{
			name: "pass - ClearAsfDisallowXRP",
			setter: func(s *AccountSet) {
				s.ClearAsfDisallowXRP()
			},
			expected: AsfDisallowXRP,
		},
		{
			name: "pass - ClearAsfDisableMaster",
			setter: func(s *AccountSet) {
				s.ClearAsfDisableMaster()
			},
			expected: AsfDisableMaster,
		},
		{
			name: "pass - ClearAsfAccountTxnID",
			setter: func(s *AccountSet) {
				s.ClearAsfAccountTxnID()
			},
			expected: AsfAccountTxnID,
		},
		{
			name: "pass - AsfNoFreeze",
			setter: func(s *AccountSet) {
				s.ClearAsfNoFreeze()
			},
			expected: AsfNoFreeze,
		},
		{
			name: "pass - AsfGlobalFreeze",
			setter: func(s *AccountSet) {
				s.ClearAsfGlobalFreeze()
			},
			expected: AsfGlobalFreeze,
		},
		{
			name: "pass - ClearAsfDefaultRipple",
			setter: func(s *AccountSet) {
				s.ClearAsfDefaultRipple()
			},
			expected: AsfDefaultRipple,
		},
		{
			name: "pass - ClearAsfDepositAuth",
			setter: func(s *AccountSet) {
				s.ClearAsfDepositAuth()
			},
			expected: AsfDepositAuth,
		},
		{
			name: "pass - ClearAsfAuthorizedNFTokenMinter",
			setter: func(s *AccountSet) {
				s.ClearAsfAuthorizedNFTokenMinter()
			},
			expected: AsfAuthorizedNFTokenMinter,
		},
		{
			name: "pass - ClearAsfDisallowIncomingNFTokenOffer",
			setter: func(s *AccountSet) {
				s.ClearAsfDisallowIncomingNFTokenOffer()
			},
			expected: AsfDisallowIncomingNFTokenOffer,
		},
		{
			name: "pass - ClearAsfDisallowIncomingCheck",
			setter: func(s *AccountSet) {
				s.ClearAsfDisallowIncomingCheck()
			},
			expected: AsfDisallowIncomingCheck,
		},
		{
			name: "pass - ClearAsfDisallowIncomingPayChan",
			setter: func(s *AccountSet) {
				s.ClearAsfDisallowIncomingPayChan()
			},
			expected: AsfDisallowIncomingPayChan,
		},
		{
			name: "pass - ClearAsfDisallowIncomingTrustLine",
			setter: func(s *AccountSet) {
				s.ClearAsfDisallowIncomingTrustLine()
			},
			expected: AsfDisallowIncomingTrustLine,
		},
		{
			name: "pass - ClearAsfAllowTrustLineClawback",
			setter: func(s *AccountSet) {
				s.ClearAsfAllowTrustLineClawback()
			},
			expected: AsfAllowTrustLineClawback,
		},
		{
			name: "pass - ClearAsfAllowTrustLineLocking",
			setter: func(s *AccountSet) {
				s.ClearAsfAllowTrustLineLocking()
			},
			expected: AsfAllowTrustLineLocking,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &AccountSet{}
			tt.setter(s)
			if s.ClearFlag != tt.expected {
				t.Errorf("Expected Flags to be %d, got %d", tt.expected, s.Flags)
			}
		})
	}
}

func TestAccountSet_Validate(t *testing.T) {
	validBaseTx := BaseTx{
		Account:         "r7dawf5hSG71faLnCrPiAQ5DkXfVxULPs",
		TransactionType: AccountSetTx,
		Fee:             types.XRPCurrencyAmount(1),
		Sequence:        1234,
		SigningPubKey:   "ghijk",
		TxnSignature:    "A1B2C3D4E5F6",
	}

	testCases := []struct {
		name        string
		accountSet  *AccountSet
		expectedErr error
	}{
		{
			name: "pass - Valid AccountSet",
			accountSet: &AccountSet{
				BaseTx:       validBaseTx,
				ClearFlag:    1,
				SetFlag:      2,
				Domain:       new("6578616D706C652E636F6D"),
				EmailHash:    types.EmailHash("98B4375E1D753E5A3F075C48A3C9AE0A"),
				MessageKey:   new("020000000000000000000000000000000000000000000000000000000000000001"),
				TransferRate: types.TransferRate(1000000001),
				TickSize:     types.TickSize(5),
			},
		},
		{
			name: "pass - Valid AccountSet without options, just the commons fields",
			accountSet: &AccountSet{
				BaseTx: validBaseTx,
			},
		},
		{
			name: "pass - Valid AccountSet TransferRate set to 0 to disable it",
			accountSet: &AccountSet{
				BaseTx:       validBaseTx,
				TransferRate: types.TransferRate(0),
			},
		},
		{
			name: "pass - Valid AccountSet TransferRate at minimum",
			accountSet: &AccountSet{
				BaseTx:       validBaseTx,
				TransferRate: types.TransferRate(1000000000),
			},
		},
		{
			name: "pass - Valid AccountSet TransferRate at maximum",
			accountSet: &AccountSet{
				BaseTx:       validBaseTx,
				TransferRate: types.TransferRate(2000000000),
			},
		},
		{
			name: "pass - Valid AccountSet ClearFlag at minimum",
			accountSet: &AccountSet{
				BaseTx:    validBaseTx,
				ClearFlag: AsfRequireDest,
			},
		},
		{
			name: "pass - Valid AccountSet ClearFlag at maximum",
			accountSet: &AccountSet{
				BaseTx:    validBaseTx,
				ClearFlag: AsfAllowTrustLineLocking,
			},
		},
		{
			name: "pass - Valid AccountSet SetFlag at minimum",
			accountSet: &AccountSet{
				BaseTx:  validBaseTx,
				SetFlag: AsfRequireDest,
			},
		},
		{
			name: "pass - Valid AccountSet SetFlag at maximum",
			accountSet: &AccountSet{
				BaseTx:  validBaseTx,
				SetFlag: AsfAllowTrustLineLocking,
			},
		},
		{
			name: "fail - Invalid AccountSet with high SetFlag",
			accountSet: &AccountSet{
				BaseTx:  validBaseTx,
				SetFlag: 18, // too high
			},
			expectedErr: ErrAccountSetInvalidSetFlag,
		},
		{
			name: "fail - Invalid AccountSet with reserved SetFlag",
			accountSet: &AccountSet{
				BaseTx:  validBaseTx,
				SetFlag: reservedAccountSetFlagHooks,
			},
			expectedErr: ErrAccountSetInvalidSetFlag,
		},
		{
			name: "fail - Invalid AccountSet with high ClearFlag",
			accountSet: &AccountSet{
				BaseTx:    validBaseTx,
				ClearFlag: 18, // too high
			},
			expectedErr: ErrAccountSetInvalidClearFlag,
		},
		{
			name: "fail - Invalid AccountSet with reserved ClearFlag",
			accountSet: &AccountSet{
				BaseTx:    validBaseTx,
				ClearFlag: reservedAccountSetFlagHooks,
			},
			expectedErr: ErrAccountSetInvalidClearFlag,
		},
		{
			name: "fail - Invalid AccountSet with TransferRate just above zero",
			accountSet: &AccountSet{
				BaseTx:       validBaseTx,
				TransferRate: types.TransferRate(1),
			},
			expectedErr: ErrAccountSetInvalidTransferRate,
		},
		{
			name: "fail - Invalid AccountSet with TransferRate just below minimum",
			accountSet: &AccountSet{
				BaseTx:       validBaseTx,
				TransferRate: types.TransferRate(999999999),
			},
			expectedErr: ErrAccountSetInvalidTransferRate,
		},
		{
			name: "fail - Invalid AccountSet with TransferRate above maximum",
			accountSet: &AccountSet{
				BaseTx:       validBaseTx,
				TransferRate: types.TransferRate(2000000001),
			},
			expectedErr: ErrAccountSetInvalidTransferRate,
		},
		{
			name: "fail - Invalid AccountSet with low TickSize",
			accountSet: &AccountSet{
				BaseTx:   validBaseTx,
				TickSize: types.TickSize(2),
			},
			expectedErr: ErrAccountSetInvalidTickSize,
		},
		{
			name: "fail - Invalid AccountSet with high TickSize",
			accountSet: &AccountSet{
				BaseTx:   validBaseTx,
				TickSize: types.TickSize(16),
			},
			expectedErr: ErrAccountSetInvalidTickSize,
		},
		{
			name: "pass - Valid AccountSet TickSize set to 0 to disable it",
			accountSet: &AccountSet{
				BaseTx:   validBaseTx,
				TickSize: types.TickSize(0),
			},
		},
		{
			name: "fail - Invalid AccountSet with SetFlag equal to ClearFlag",
			accountSet: &AccountSet{
				BaseTx:    validBaseTx,
				SetFlag:   AsfRequireDest,
				ClearFlag: AsfRequireDest,
			},
			expectedErr: ErrAccountSetMutuallyExclusiveFlags,
		},
		{
			name: "pass - empty Domain clears value",
			accountSet: &AccountSet{
				BaseTx: validBaseTx,
				Domain: new(""),
			},
		},
		{
			name: "pass - Domain at max 256 bytes",
			accountSet: &AccountSet{
				BaseTx: validBaseTx,
				Domain: new(strings.Repeat("ab", MaxDomainLength)),
			},
		},
		{
			name: "fail - non-hex Domain",
			accountSet: &AccountSet{
				BaseTx: validBaseTx,
				Domain: new("example.com"),
			},
			expectedErr: ErrAccountSetInvalidDomain,
		},
		{
			name: "fail - odd-length hex Domain",
			accountSet: &AccountSet{
				BaseTx: validBaseTx,
				Domain: new("A5B21758D2318FA2C"),
			},
			expectedErr: ErrAccountSetInvalidDomain,
		},
		{
			name: "fail - Domain exceeds 256 bytes",
			accountSet: &AccountSet{
				BaseTx: validBaseTx,
				Domain: new(strings.Repeat("ab", MaxDomainLength+1)),
			},
			expectedErr: ErrAccountSetInvalidDomain,
		},
		{
			name: "pass - empty EmailHash clears value",
			accountSet: &AccountSet{
				BaseTx:    validBaseTx,
				EmailHash: types.EmailHash(""),
			},
		},
		{
			name: "pass - zero EmailHash clears value",
			accountSet: &AccountSet{
				BaseTx:    validBaseTx,
				EmailHash: types.EmailHash(types.Hash128(strings.Repeat("0", Hex128Length))),
			},
		},
		{
			name: "fail - non-hex EmailHash",
			accountSet: &AccountSet{
				BaseTx:    validBaseTx,
				EmailHash: types.EmailHash("not-hex-email-hash-1234567890123"),
			},
			expectedErr: ErrAccountSetInvalidEmailHash,
		},
		{
			name: "fail - EmailHash wrong length (too short)",
			accountSet: &AccountSet{
				BaseTx:    validBaseTx,
				EmailHash: types.EmailHash("1234567890abcdef"),
			},
			expectedErr: ErrAccountSetInvalidEmailHash,
		},
		{
			name: "fail - EmailHash wrong length (30 zeros)",
			accountSet: &AccountSet{
				BaseTx:    validBaseTx,
				EmailHash: types.EmailHash(types.Hash128(strings.Repeat("0", Hex128Length-2))),
			},
			expectedErr: ErrAccountSetInvalidEmailHash,
		},
		{
			name: "pass - empty MessageKey clears value",
			accountSet: &AccountSet{
				BaseTx:     validBaseTx,
				MessageKey: new(""),
			},
		},
		{
			name: "pass - MessageKey secp256k1 03 prefix",
			accountSet: &AccountSet{
				BaseTx:     validBaseTx,
				MessageKey: new("03" + strings.Repeat("ab", 32)),
			},
		},
		{
			name: "pass - MessageKey Ed25519 ed prefix",
			accountSet: &AccountSet{
				BaseTx:     validBaseTx,
				MessageKey: new("ed" + strings.Repeat("12", 32)),
			},
		},
		{
			name: "fail - non-hex MessageKey",
			accountSet: &AccountSet{
				BaseTx:     validBaseTx,
				MessageKey: new("messageKey"),
			},
			expectedErr: ErrAccountSetInvalidMessageKey,
		},
		{
			name: "fail - MessageKey wrong length",
			accountSet: &AccountSet{
				BaseTx:     validBaseTx,
				MessageKey: new("02" + strings.Repeat("ab", 31)),
			},
			expectedErr: ErrAccountSetInvalidMessageKey,
		},
		{
			name: "fail - MessageKey invalid prefix",
			accountSet: &AccountSet{
				BaseTx:     validBaseTx,
				MessageKey: new("04" + strings.Repeat("ab", 32)),
			},
			expectedErr: ErrAccountSetInvalidMessageKey,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			valid, err := tc.accountSet.Validate()

			if tc.expectedErr != nil {
				require.False(t, valid)
				require.ErrorIs(t, err, tc.expectedErr)
				return
			}

			require.True(t, valid)
			require.NoError(t, err)
		})
	}
}

func TestAccountSet_Flatten(t *testing.T) {
	tests := []struct {
		name       string
		accountSet *AccountSet
		expected   FlatTransaction
	}{
		{
			name: "pass - Flatten with all fields",
			accountSet: &AccountSet{
				BaseTx: BaseTx{
					Account:         "r7dawf5hSG71faLnCrPiAQ5DkXfVxULPs",
					TransactionType: AccountSetTx,
					Fee:             types.XRPCurrencyAmount(1),
					Sequence:        1234,
					SigningPubKey:   "ghijk",
					TxnSignature:    "A1B2C3D4E5F6",
				},
				ClearFlag:     AsfRequireDest,
				Domain:        new("A5B21758D2318FA2C"),
				EmailHash:     types.EmailHash("1234567890abcdef"),
				MessageKey:    new("messagekey"),
				NFTokenMinter: new("nftokenminter"),
				SetFlag:       AsfRequireAuth,
				TransferRate:  types.TransferRate(1000000001),
				TickSize:      types.TickSize(5),
				WalletLocator: types.WalletLocator("walletLocator"),
				WalletSize:    types.WalletSize(10),
			},
			expected: FlatTransaction{
				"Account":         "r7dawf5hSG71faLnCrPiAQ5DkXfVxULPs",
				"TransactionType": "AccountSet",
				"Fee":             "1",
				"Sequence":        uint32(1234),
				"SigningPubKey":   "ghijk",
				"TxnSignature":    "A1B2C3D4E5F6",
				"ClearFlag":       AsfRequireDest,
				"Domain":          "A5B21758D2318FA2C",
				"EmailHash":       "1234567890abcdef",
				"MessageKey":      "messagekey",
				"NFTokenMinter":   "nftokenminter",
				"SetFlag":         AsfRequireAuth,
				"TransferRate":    uint32(1000000001),
				"TickSize":        uint8(5),
				"WalletLocator":   "walletLocator",
				"WalletSize":      uint32(10),
			},
		},
		{
			name: "pass - Flatten with empty string or value set to 0 to remove/disable the fields",
			accountSet: &AccountSet{
				BaseTx: BaseTx{
					Account:         "r7dawf5hSG71faLnCrPiAQ5DkXfVxULPs",
					TransactionType: AccountSetTx,
					Fee:             types.XRPCurrencyAmount(1),
					Sequence:        1234,
					SigningPubKey:   "ghijk",
					TxnSignature:    "A1B2C3D4E5F6",
				},
				Domain:        new(""),
				EmailHash:     types.EmailHash(""),
				TickSize:      types.TickSize(0),
				TransferRate:  types.TransferRate(0),
				NFTokenMinter: new(""),
				WalletLocator: types.WalletLocator(""),
				WalletSize:    types.WalletSize(0),
			},
			expected: FlatTransaction{
				"Account":         "r7dawf5hSG71faLnCrPiAQ5DkXfVxULPs",
				"TransactionType": "AccountSet",
				"Fee":             "1",
				"Sequence":        uint32(1234),
				"SigningPubKey":   "ghijk",
				"TxnSignature":    "A1B2C3D4E5F6",
				"Domain":          "",
				"EmailHash":       zeroHash128,
				"TickSize":        uint8(0),
				"TransferRate":    uint32(0),
				"NFTokenMinter":   "",
				"WalletLocator":   "",
				"WalletSize":      uint32(0),
			},
		},
		{
			name: "pass - Flatten with required strings only",
			accountSet: &AccountSet{
				BaseTx: BaseTx{
					Account:         "r7dawf5hSG71faLnCrPiAQ5DkXfVxULPs",
					TransactionType: AccountSetTx,
					Fee:             types.XRPCurrencyAmount(1),
					Sequence:        1234,
					SigningPubKey:   "ghijk",
					TxnSignature:    "A1B2C3D4E5F6",
				},
			},
			expected: FlatTransaction{
				"Account":         "r7dawf5hSG71faLnCrPiAQ5DkXfVxULPs",
				"TransactionType": "AccountSet",
				"Fee":             "1",
				"Sequence":        uint32(1234),
				"SigningPubKey":   "ghijk",
				"TxnSignature":    "A1B2C3D4E5F6",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			flattened := tc.accountSet.Flatten()
			require.Equal(t, tc.expected, flattened)
		})
	}
}

func TestAccountSet_TxType(t *testing.T) {
	entry := &AccountSet{}
	assert.Equal(t, AccountSetTx, entry.TxType())
}

func TestAccountSet_Unmarshal(t *testing.T) {
	tests := []struct {
		name                 string
		jsonData             string
		expectUnmarshalError bool
	}{
		{
			name: "pass - full AccountSet",
			jsonData: `{
				"TransactionType": "AccountSet",
				"Account": "rEXAMPLE123456789ABCDEFGHJKLMNPQRSTUVWXYZ",
				"Fee": "10",
				"Sequence": 1,
				"Flags": 2147483648,
				"LastLedgerSequence": 12345678,
				"SetFlag": 5,
				"ClearFlag": 6,
				"Domain": "6578616D706C652E636F6D", 
				"EmailHash": "98B4375E1D753E5A3F075C48A3C9AE0A",
				"MessageKey": "020000000000000000000000000000000000000000000000000000000000000001",
				"TransferRate": 1005000000,
				"TickSize": 5,
				"NFTokenMinter": "rNFTMINTERADDRESS123456789ABCDEFGHJKLMNPQRSTUVWXYZ",
				"NetworkID": 1024,
				"Memos": [
					{
						"Memo": {
							"MemoType": "74657374",
							"MemoData": "48656C6C6F2C20584D52"
						}
					}
				],
				"Signers": [
					{
					"Signer": {
						"Account": "rSIGNER123456789ABCDEFGHJKLMNPQRSTUVWXYZ",
						"SigningPubKey": "ED5F93AB1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF12345678",
						"TxnSignature": "3045022100D7F67A81F343...B87D"
					}
					}
				],
				"SourceTag": 12345,
				"SigningPubKey": "ED5F93AB1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF12345678",
				"TxnSignature": "3045022100D7F67A81F343...B87D"
			}`,
			expectUnmarshalError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var accountSet AccountSet
			err := json.Unmarshal([]byte(tt.jsonData), &accountSet)
			if (err != nil) != tt.expectUnmarshalError {
				t.Errorf("Unmarshal() error = %v, expectUnmarshalError %v", err, tt.expectUnmarshalError)
				return
			}
		})
	}
}
