package transaction

import (
	"math"
	"strings"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestIsSigner(t *testing.T) {
	// taggedSigner is an X-address carrying a tag. Signer.Account has no companion tag
	// field, and the binary codec routes an embedded tag by field name, so an unrejected
	// one is written as a SourceTag inside the Signer object instead of failing the encode.
	taggedSigner, err := addresscodec.ClassicAddressToXAddress("r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW", 42, true, false)
	require.NoError(t, err)
	taglessSigner, err := addresscodec.ClassicAddressToXAddress("r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW", 0, false, false)
	require.NoError(t, err)

	tests := []struct {
		name     string
		input    types.SignerData
		expected bool
		wantErr  error
	}{
		{
			name: "pass - valid Signer object",
			input: types.SignerData{
				Account:       "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				TxnSignature:  "0123456789abcdef",
				SigningPubKey: "abcdef0123456789",
			},
			expected: true,
		},
		{
			name: "pass - untagged X-address account",
			input: types.SignerData{
				Account:       types.Address(taglessSigner),
				TxnSignature:  "0123456789abcdef",
				SigningPubKey: "abcdef0123456789",
			},
			expected: true,
		},
		{
			name: "fail - tagged X-address account",
			input: types.SignerData{
				Account:       types.Address(taggedSigner),
				TxnSignature:  "0123456789abcdef",
				SigningPubKey: "abcdef0123456789",
			},
			expected: false,
			wantErr:  ErrSignerAccountTagNotAllowed,
		},
		{
			name: "fail - ACCOUNT_ZERO account",
			input: types.SignerData{
				Account:       "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
				TxnSignature:  "0123456789abcdef",
				SigningPubKey: "abcdef0123456789",
			},
			expected: false,
			wantErr:  ErrSignerAccountZero,
		},
		{
			name: "fail - Signer object with missing fields",
			input: types.SignerData{
				Account:       "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				SigningPubKey: "abcdef0123456789",
			},
			expected: false,
		},
		{
			name: "fail - invalid Signer object with empty XRPL account",
			input: types.SignerData{
				Account:       "  ",
				SigningPubKey: "abcdef0123456789",
				TxnSignature:  "0123456789abcdef",
			},
			expected: false,
		},
		{
			name: "fail - invalid Signer object with invalid XRPL account",
			input: types.SignerData{
				Account:       "invalid",
				SigningPubKey: "abcdef0123456789",
				TxnSignature:  "0123456789abcdef",
			},
			expected: false,
		},
		{
			name: "fail - invalid Signer object with empty TxnSignature",
			input: types.SignerData{
				Account:       "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				TxnSignature:  "  ",
				SigningPubKey: "abcdef0123456789",
			},
			expected: false,
		},
		{
			name: "fail - invalid Signer object with empty SigningPubKey",
			input: types.SignerData{
				Account:       "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				TxnSignature:  "0123456789abcdef",
				SigningPubKey: "  ",
			},
			expected: false,
		},
		{
			name:     "fail - nil object",
			input:    types.SignerData{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := IsSigner(tt.input)
			require.Equal(t, tt.expected, ok)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			}
		})
	}
}

func TestIsAmount(t *testing.T) {
	tests := []struct {
		name            string
		input           types.CurrencyAmount
		fieldName       string
		isFieldRequired bool
		expected        bool
	}{
		{
			name:            "pass - valid XRP amount",
			input:           types.XRPCurrencyAmount(1000000),
			fieldName:       "Amount",
			isFieldRequired: true,
			expected:        true,
		},
		{
			name: "pass - valid IssuedCurrency amount",
			input: types.IssuedCurrencyAmount{
				Value:    "100",
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
			},
			fieldName:       "Amount",
			isFieldRequired: true,
			expected:        true,
		},
		{
			name: "pass - valid MPT amount",
			input: types.MPTCurrencyAmount{
				MPTIssuanceID: "00000001A407AF5856CEF3379FAB85D584F3AA7C0E8B8C4A",
				Value:         "100",
			},
			fieldName:       "Amount",
			isFieldRequired: true,
			expected:        true,
		},
		{
			name:            "fail - required field is nil",
			input:           nil,
			fieldName:       "Amount",
			isFieldRequired: true,
			expected:        false,
		},
		{
			name:            "pass - optional field is nil",
			input:           nil,
			fieldName:       "Amount",
			isFieldRequired: false,
			expected:        true,
		},
		{
			name: "fail - invalid MPT amount with non-hex issuance ID",
			input: types.MPTCurrencyAmount{
				MPTIssuanceID: "not-hex",
				Value:         "100",
			},
			fieldName:       "Amount",
			isFieldRequired: true,
			expected:        false,
		},
		{
			name: "fail - invalid MPT amount with missing value",
			input: types.MPTCurrencyAmount{
				MPTIssuanceID: "00000001A407AF5856CEF3379FAB85D584F3AA7C0E8B8C4A",
			},
			fieldName:       "Amount",
			isFieldRequired: true,
			expected:        false,
		},
		{
			name: "fail - invalid IssuedCurrency with XRP currency",
			input: types.IssuedCurrencyAmount{
				Value:    "100",
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "XRP",
			},
			fieldName:       "Amount",
			isFieldRequired: true,
			expected:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ok, err := IsAmount(tt.input, tt.fieldName, tt.isFieldRequired); ok != tt.expected {
				t.Errorf("Expected IsAmount to return %v, but got %v with error: %v", tt.expected, ok, err)
			}
		})
	}
}

type customCurrencyAmount struct {
	types.IssuedCurrencyAmount
}

func TestIsIssuedCurrency(t *testing.T) {
	// IsIssuedCurrency returns (true, nil) on success and (false, err) on every
	// failure, so a non-nil expectedErr both selects the failure path and locks
	// in which sentinel must appear in the error chain.
	tests := []struct {
		name        string
		input       types.CurrencyAmount
		expectedErr error
	}{
		{
			name: "pass - valid IssuedCurrency object",
			input: types.IssuedCurrencyAmount{
				Value:    "100",
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
			},
		},
		{
			name: "pass - valid IssuedCurrency pointer",
			input: &types.IssuedCurrencyAmount{
				Value:    "100",
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
			},
		},
		{
			name:        "fail - untyped nil",
			input:       nil,
			expectedErr: ErrInvalidTokenFields,
		},
		{
			name:        "fail - typed nil IssuedCurrency pointer",
			input:       (*types.IssuedCurrencyAmount)(nil),
			expectedErr: ErrInvalidTokenFields,
		},
		{
			name:        "fail - typed nil XRP pointer",
			input:       (*types.XRPCurrencyAmount)(nil),
			expectedErr: ErrInvalidTokenFields,
		},
		{
			name:        "fail - typed nil MPT pointer",
			input:       (*types.MPTCurrencyAmount)(nil),
			expectedErr: ErrInvalidTokenFields,
		},
		{
			name:        "fail - typed nil custom CurrencyAmount pointer",
			input:       (*customCurrencyAmount)(nil),
			expectedErr: ErrInvalidTokenFields,
		},
		{
			name: "pass - valid IssuedCurrency object with signed zero value",
			input: types.IssuedCurrencyAmount{
				Value:    "-0",
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
			},
		},
		{
			name: "pass - valid IssuedCurrency object with zero value 0.0",
			input: types.IssuedCurrencyAmount{
				Value:    "0.0",
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
			},
		},
		{
			name: "pass - valid IssuedCurrency object with signed zero value -0.0",
			input: types.IssuedCurrencyAmount{
				Value:    "-0.0",
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
			},
		},
		{
			name: "pass - valid IssuedCurrency object with zero scientific value 0e5",
			input: types.IssuedCurrencyAmount{
				Value:    "0e5",
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
			},
		},
		{
			name:        "fail - invalid IssuedCurrency object",
			input:       types.XRPCurrencyAmount(100), // should be non XRP
			expectedErr: ErrInvalidTokenType,
		},
		{
			name: "fail - issuedCurrency object with missing currency and issuer fields",
			input: types.IssuedCurrencyAmount{
				Value: "100",
			},
			expectedErr: ErrInvalidTokenFields,
		},
		{
			name: "fail - issuedCurrency object with missing issuer and value fields",
			input: types.IssuedCurrencyAmount{
				Currency: "USD",
			},
			expectedErr: ErrInvalidTokenFields,
		},
		{
			name: "fail - issuedCurrency object with missing currency and value fields",
			input: types.IssuedCurrencyAmount{
				Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
			},
			expectedErr: ErrInvalidTokenFields,
		},
		{
			name: "fail - issuedCurrency object with empty currency",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "   ",
				Value:    "100",
			},
			expectedErr: ErrMissingTokenCurrency,
		},
		{
			name: "pass - valid IssuedCurrency object with mixed-case currency XRp",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "XRp",
				Value:    "100",
			},
		},
		{
			name: "pass - valid IssuedCurrency object with lowercase currency xrp",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "xrp",
				Value:    "100",
			},
		},
		{
			name: "fail - issuedCurrency object with XRP currency",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "XRP",
				Value:    "100",
			},
			expectedErr: ErrInvalidTokenCurrency,
		},
		{
			name: "fail - issuedCurrency object with 40-zero hex XRP currency",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "0000000000000000000000000000000000000000",
				Value:    "100",
			},
			expectedErr: ErrInvalidTokenCurrency,
		},
		{
			name: "fail - issuedCurrency object with empty value",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    "  ",
			},
			expectedErr: ErrInvalidTokenValue,
		},
		{
			name: "fail - issuedCurrency object with invalid issuer",
			input: types.IssuedCurrencyAmount{
				Issuer:   "invalid",
				Currency: "USD",
				Value:    "100",
			},
			expectedErr: ErrInvalidIssuer,
		},
		{
			name: "fail - issuedCurrency object with leading-space negative value",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    " -1",
			},
			expectedErr: ErrInvalidTokenValue,
		},
		{
			name: "fail - issuedCurrency object with negative integer value",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    "-1",
			},
			expectedErr: ErrInvalidTokenValue,
		},
		{
			name: "fail - issuedCurrency object with negative decimal value",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    "-0.5",
			},
			expectedErr: ErrInvalidTokenValue,
		},
		{
			name: "fail - issuedCurrency object with negative scientific value",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    "-1e2",
			},
			expectedErr: ErrInvalidTokenValue,
		},
		{
			name: "fail - issuedCurrency object with leading-plus sign",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    "+1",
			},
			expectedErr: bctypes.ErrInvalidStringNumber,
		},
		{
			name: "fail - issuedCurrency object with leading-zero mantissa",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    "00.1",
			},
			expectedErr: bctypes.ErrInvalidStringNumber,
		},
		{
			name: "fail - issuedCurrency object with multiple decimal points",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    "1.2.3",
			},
			expectedErr: bctypes.ErrInvalidStringNumber,
		},
		{
			name: "fail - issuedCurrency object with bare decimal point",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    ".",
			},
			expectedErr: bctypes.ErrInvalidStringNumber,
		},
		{
			name: "fail - issuedCurrency object with exponent out of range",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    "1e500",
			},
			expectedErr: ErrInvalidTokenValue,
		},
		{
			name: "fail - issuedCurrency object with precision overflow (17 digits)",
			input: types.IssuedCurrencyAmount{
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
				Value:    "12345678901234567",
			},
			expectedErr: ErrInvalidTokenValue,
		},
		{
			name:        "fail - empty object",
			input:       types.IssuedCurrencyAmount{},
			expectedErr: ErrInvalidTokenFields,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := IsIssuedCurrency(tt.input)
			if err != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.False(t, ok)
				return
			}
			require.NoError(t, tt.expectedErr)
			require.True(t, ok)
		})
	}
}

func TestIsMPTCurrency(t *testing.T) {
	tests := []struct {
		name     string
		input    types.CurrencyAmount
		expected bool
	}{
		{
			name: "pass - valid MPTCurrencyAmount",
			input: types.MPTCurrencyAmount{
				MPTIssuanceID: "00000001A407AF5856CEF3379FAB85D584F3AA7C0E8B8C4A",
				Value:         "100",
			},
			expected: true,
		},
		{
			name:     "fail - non-MPT type (XRP)",
			input:    types.XRPCurrencyAmount(100),
			expected: false,
		},
		{
			name: "fail - non-MPT type (IssuedCurrency)",
			input: types.IssuedCurrencyAmount{
				Value:    "100",
				Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				Currency: "USD",
			},
			expected: false,
		},
		{
			name: "fail - missing MPTIssuanceID",
			input: types.MPTCurrencyAmount{
				Value: "100",
			},
			expected: false,
		},
		{
			name: "fail - non-hex MPTIssuanceID",
			input: types.MPTCurrencyAmount{
				MPTIssuanceID: "not-a-hex-string",
				Value:         "100",
			},
			expected: false,
		},
		{
			name: "fail - empty value",
			input: types.MPTCurrencyAmount{
				MPTIssuanceID: "00000001A407AF5856CEF3379FAB85D584F3AA7C0E8B8C4A",
			},
			expected: false,
		},
		{
			name: "fail - negative value",
			input: types.MPTCurrencyAmount{
				MPTIssuanceID: "00000001A407AF5856CEF3379FAB85D584F3AA7C0E8B8C4A",
				Value:         "-5",
			},
			expected: false,
		},
		{
			name: "fail - fractional value",
			input: types.MPTCurrencyAmount{
				MPTIssuanceID: "00000001A407AF5856CEF3379FAB85D584F3AA7C0E8B8C4A",
				Value:         "10.5",
			},
			expected: false,
		},
		{
			name: "fail - value exceeds max int64",
			input: types.MPTCurrencyAmount{
				MPTIssuanceID: "00000001A407AF5856CEF3379FAB85D584F3AA7C0E8B8C4A",
				Value:         "9223372036854775808",
			},
			expected: false,
		},
		{
			name:     "fail - empty object",
			input:    types.MPTCurrencyAmount{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ok, err := IsMPTCurrency(tt.input); ok != tt.expected {
				t.Errorf("Expected IsMPTCurrency to return %v, but got %v with error: %v", tt.expected, ok, err)
			}
		})
	}
}

func TestIsMemo(t *testing.T) {
	t.Run("pass - valid Memo object with all fields", func(t *testing.T) {
		obj := types.Memo{
			MemoData:   "0123456789abcdef",
			MemoFormat: "abcdef0123456789",
			MemoType:   "abcdef0123456789",
		}

		ok, _ := IsMemo(obj)

		if !(ok) {
			t.Errorf("Expected IsMemo to return true, but got false")
		}
	})

	t.Run("pass - valid memo object with missing fields", func(t *testing.T) {
		obj := types.Memo{
			MemoData: "0123456789abcdef",
		}

		ok, err := IsMemo(obj)

		if !ok {
			t.Errorf("Expected IsMemo to return true, but got false with error: %v", err)
		}
	})

	t.Run("fail - memo object with MemoData non hex value", func(t *testing.T) {
		obj := types.Memo{
			MemoData: "bob",
		}

		if ok, _ := IsMemo(obj); ok {
			t.Errorf("Expected IsMemo to return false, but got true")
		}
	})

	t.Run("fail - memo object with MemoFormat non hex value", func(t *testing.T) {
		obj := types.Memo{
			MemoData:   "0123456789abcdef",
			MemoFormat: "non-hex",
		}

		if ok, _ := IsMemo(obj); ok {
			t.Errorf("Expected IsMemo to return false, but got true")
		}
	})

	t.Run("fail - memo object with MemoType non hex value", func(t *testing.T) {
		obj := types.Memo{
			MemoData:   "0123456789abcdef",
			MemoFormat: "0123456789abcdef",
			MemoType:   "non-hex",
		}

		if ok, _ := IsMemo(obj); ok {
			t.Errorf("Expected IsMemo to return false, but got true")
		}
	})

	t.Run("fail - empty object", func(t *testing.T) {
		obj := types.Memo{}
		if ok, _ := IsMemo(obj); ok {
			t.Errorf("Expected IsMemo to return false, but got true")
		}
	})
}

func TestIsAsset(t *testing.T) {
	t.Run("pass - valid Asset object with currency XRP only", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "XRP",
		}

		ok, err := IsAsset(obj)
		require.NoError(t, err)
		require.True(t, ok)
	})

	t.Run("fail - invalid Asset object with currency XRP and an issuer defined", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "XRP",
			Issuer:   "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		}

		ok, err := IsAsset(obj)
		require.ErrorIs(t, err, ErrInvalidAssetIssuer)
		require.False(t, ok)
	})

	t.Run("fail - invalid Asset object with currency XRP and whitespace issuer", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "XRP",
			Issuer:   " ",
		}

		ok, err := IsAsset(obj)
		require.ErrorIs(t, err, ErrInvalidAssetIssuer)
		require.False(t, ok)
	})

	t.Run("pass - valid Asset object with 40-zero hex XRP only", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "0000000000000000000000000000000000000000",
		}

		ok, err := IsAsset(obj)
		require.NoError(t, err)
		require.True(t, ok)
	})

	t.Run("fail - invalid Asset object with 40-zero hex XRP and an issuer defined", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "0000000000000000000000000000000000000000",
			Issuer:   "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		}

		ok, err := IsAsset(obj)
		require.ErrorIs(t, err, ErrInvalidAssetIssuer)
		require.False(t, ok)
	})

	t.Run("fail - invalid Asset object with 40-zero hex XRP and whitespace issuer", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "0000000000000000000000000000000000000000",
			Issuer:   " ",
		}

		ok, err := IsAsset(obj)
		require.ErrorIs(t, err, ErrInvalidAssetIssuer)
		require.False(t, ok)
	})

	t.Run("pass - valid Asset object with mixed-case currency xrP and issuer", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "xrP",
			Issuer:   "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		}

		ok, err := IsAsset(obj)
		require.NoError(t, err)
		require.True(t, ok)
	})

	t.Run("fail - invalid Asset object with mixed-case currency xrP without issuer", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "xrP",
		}

		ok, err := IsAsset(obj)
		require.ErrorIs(t, err, ErrInvalidAssetIssuer)
		require.False(t, ok)
	})

	t.Run("pass - valid Asset object with lowercase currency xrp and issuer", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "xrp",
			Issuer:   "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		}

		ok, err := IsAsset(obj)
		require.NoError(t, err)
		require.True(t, ok)
	})

	t.Run("fail - invalid Asset object with currency only and different than XRP", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "USD", // missing issuer
		}

		ok, err := IsAsset(obj)

		if ok {
			t.Errorf("Expected IsAsset to return true, but got false with error: %v", err)
		}
	})

	t.Run("pass - valid Asset object with currency and issuer", func(t *testing.T) {
		obj := ledger.Asset{
			Currency: "USD",
			Issuer:   "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		}

		ok, err := IsAsset(obj)

		if !ok {
			t.Errorf("Expected IsAsset to return true, but got false with error: %v", err)
		}
	})

	t.Run("fail - Asset object with missing currency", func(t *testing.T) {
		obj := ledger.Asset{
			Issuer: "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		}

		ok, err := IsAsset(obj)

		if ok {
			t.Errorf("Expected IsAsset to return false, but got true")
		} else if err == nil {
			t.Errorf("Expected an error, but got nil")
		}
	})

	t.Run("fail - empty Asset object", func(t *testing.T) {
		obj := ledger.Asset{}

		ok, err := IsAsset(obj)

		if ok {
			t.Errorf("Expected IsAsset to return false, but got true")
		} else if err == nil {
			t.Errorf("Expected an error, but got nil")
		}
	})

	t.Run("pass - valid MPT asset", func(t *testing.T) {
		obj := ledger.Asset{
			MPTIssuanceID: "983F536DBB46D5BBF43A0B5890576874EE1CF48CE31CA508A529EC17CD1A90EF",
		}

		ok, err := IsAsset(obj)

		if !ok {
			t.Errorf("Expected IsAsset to return true, but got false with error: %v", err)
		}
	})

	t.Run("fail - MPT asset with currency set", func(t *testing.T) {
		obj := ledger.Asset{
			MPTIssuanceID: "983F536DBB46D5BBF43A0B5890576874EE1CF48CE31CA508A529EC17CD1A90EF",
			Currency:      "USD",
		}

		ok, _ := IsAsset(obj)

		if ok {
			t.Errorf("Expected IsAsset to return false, but got true")
		}
	})

	t.Run("fail - MPT asset with issuer set", func(t *testing.T) {
		obj := ledger.Asset{
			MPTIssuanceID: "983F536DBB46D5BBF43A0B5890576874EE1CF48CE31CA508A529EC17CD1A90EF",
			Issuer:        "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		}

		ok, _ := IsAsset(obj)

		if ok {
			t.Errorf("Expected IsAsset to return false, but got true")
		}
	})

	t.Run("fail - MPT asset with non-hex ID", func(t *testing.T) {
		obj := ledger.Asset{
			MPTIssuanceID: "not-a-hex-string",
		}

		ok, _ := IsAsset(obj)

		if ok {
			t.Errorf("Expected IsAsset to return false, but got true")
		}
	})
}

func TestAMM_ValidateAssetPair(t *testing.T) {
	baseTx := func(txType TxType) BaseTx {
		return BaseTx{
			Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
			TransactionType: txType,
			Fee:             types.XRPCurrencyAmount(10),
			Sequence:        1,
		}
	}

	const (
		issuerA = types.Address("rP9jPyP5kyvFRb6ZiRghAGw5u8SGAmU4bd")
		issuerB = types.Address("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh")
		mptHex  = "00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC"
	)

	xIssuerA, err := addresscodec.ClassicAddressToXAddress(issuerA.String(), 0, false, false)
	require.NoError(t, err)

	pairs := []struct {
		name    string
		asset   ledger.Asset
		asset2  ledger.Asset
		wantErr error
	}{
		{
			name:    "fail - XRP and XRP",
			asset:   ledger.Asset{Currency: "XRP"},
			asset2:  ledger.Asset{Currency: "XRP"},
			wantErr: ErrAMMAtLeastOneAssetMustBeNonXRP,
		},
		{
			name:    "fail - XRP and 40-zero hex XRP",
			asset:   ledger.Asset{Currency: "XRP"},
			asset2:  ledger.Asset{Currency: "0000000000000000000000000000000000000000"},
			wantErr: ErrAMMAtLeastOneAssetMustBeNonXRP,
		},
		{
			name:    "fail - 40-zero hex XRP and 40-zero hex XRP",
			asset:   ledger.Asset{Currency: "0000000000000000000000000000000000000000"},
			asset2:  ledger.Asset{Currency: "0000000000000000000000000000000000000000"},
			wantErr: ErrAMMAtLeastOneAssetMustBeNonXRP,
		},
		{
			name:    "fail - duplicate issued xrp with same issuer",
			asset:   ledger.Asset{Currency: "xrp", Issuer: issuerA},
			asset2:  ledger.Asset{Currency: "xrp", Issuer: issuerA},
			wantErr: ErrAMMDuplicateAssets,
		},
		{
			name:    "fail - duplicate issued xrp with classic and equivalent X-address issuer",
			asset:   ledger.Asset{Currency: "xrp", Issuer: issuerA},
			asset2:  ledger.Asset{Currency: "xrp", Issuer: types.Address(xIssuerA)},
			wantErr: ErrAMMDuplicateAssets,
		},
		{
			name:    "fail - issued xrp and equivalent 40-char hex with same issuer",
			asset:   ledger.Asset{Currency: "xrp", Issuer: issuerA},
			asset2:  ledger.Asset{Currency: "0000000000000000000000007872700000000000", Issuer: issuerA},
			wantErr: ErrAMMDuplicateAssets,
		},
		{
			name:    "fail - duplicate MPT with different hex case",
			asset:   ledger.Asset{MPTIssuanceID: mptHex},
			asset2:  ledger.Asset{MPTIssuanceID: strings.ToLower(mptHex)},
			wantErr: ErrAMMDuplicateAssets,
		},
		{
			name:   "pass - same issued xrp with distinct issuers",
			asset:  ledger.Asset{Currency: "xrp", Issuer: issuerA},
			asset2: ledger.Asset{Currency: "xrp", Issuer: issuerB},
		},
		{
			name:   "pass - case-sensitive distinct codes xrP and xrp with same issuer",
			asset:  ledger.Asset{Currency: "xrP", Issuer: issuerA},
			asset2: ledger.Asset{Currency: "xrp", Issuer: issuerA},
		},
	}

	for _, pair := range pairs {
		txs := []struct {
			name string
			tx   interface{ Validate() (bool, error) }
		}{
			{
				name: "AMMBid",
				tx:   &AMMBid{BaseTx: baseTx(AMMBidTx), Asset: pair.asset, Asset2: pair.asset2},
			},
			{
				name: "AMMVote",
				tx:   &AMMVote{BaseTx: baseTx(AMMVoteTx), Asset: pair.asset, Asset2: pair.asset2},
			},
			{
				name: "AMMDelete",
				tx:   &AMMDelete{BaseTx: baseTx(AMMDeleteTx), Asset: pair.asset, Asset2: pair.asset2},
			},
			{
				name: "AMMDeposit",
				tx: &AMMDeposit{
					BaseTx: baseTx(AMMDepositTx),
					Asset:  pair.asset,
					Asset2: pair.asset2,
					Amount: types.XRPCurrencyAmount(100),
				},
			},
			{
				name: "AMMWithdraw",
				tx: &AMMWithdraw{
					BaseTx:    baseTx(AMMWithdrawTx),
					Asset:     pair.asset,
					Asset2:    pair.asset2,
					Amount:    types.XRPCurrencyAmount(100),
					LPTokenIn: types.IssuedCurrencyAmount{Currency: "USD", Issuer: issuerA, Value: "10"},
				},
			},
		}

		for _, tc := range txs {
			t.Run(tc.name+"/"+pair.name, func(t *testing.T) {
				ok, err := tc.tx.Validate()
				require.ErrorIs(t, err, pair.wantErr)
				require.Equal(t, pair.wantErr == nil, ok)
			})
		}
	}
}

func TestIsPath(t *testing.T) {
	taggedIssuerXAddr, err := addresscodec.ClassicAddressToXAddress("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", 123, true, false)
	require.NoError(t, err)
	taglessIssuerXAddr, err := addresscodec.ClassicAddressToXAddress("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", 0, false, false)
	require.NoError(t, err)

	tests := []struct {
		name     string
		input    []PathStep
		expected bool
	}{
		{
			name: "pass - valid path with account only",
			input: []PathStep{
				{Account: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: true,
		},
		{
			name: "pass - valid path with currency only",
			input: []PathStep{
				{Currency: "USD"},
			},
			expected: true,
		},
		{
			name: "pass - valid path with issuer only",
			input: []PathStep{
				{Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: true,
		},
		{
			name: "pass - valid path with currency and issuer",
			input: []PathStep{
				{Currency: "USD", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: true,
		},
		{
			name: "pass - valid path with mpt_issuance_id only",
			input: []PathStep{
				{MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8"},
			},
			expected: true,
		},
		{
			name: "pass - valid path with mpt_issuance_id and matching issuer",
			input: []PathStep{
				{
					MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
					Issuer:        "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
				},
			},
			expected: true,
		},
		{
			name: "pass - valid path with mpt_issuance_id followed by currency hop",
			input: []PathStep{
				{MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8"},
				{Currency: "USD", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: true,
		},
		{
			name: "fail - invalid path with mpt_issuance_id having zero embedded issuer",
			input: []PathStep{
				{MPTIssuanceID: "000000010000000000000000000000000000000000000000"},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with mpt_issuance_id and tagged X-address issuer",
			input: []PathStep{
				{
					MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
					Issuer:        types.Address(taggedIssuerXAddr),
				},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with mpt_issuance_id and tagless X-address issuer",
			input: []PathStep{
				{
					MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
					Issuer:        types.Address(taglessIssuerXAddr),
				},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with mpt_issuance_id followed by account hop",
			input: []PathStep{
				{MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8"},
				{Account: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with mpt_issuance_id followed by bare issuer hop",
			input: []PathStep{
				{MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8"},
				{Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with mpt_issuance_id and mismatched issuer",
			input: []PathStep{
				{
					MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
					Issuer:        "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with malformed mpt_issuance_id",
			input: []PathStep{
				{MPTIssuanceID: "1234"},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with currency and mpt_issuance_id",
			input: []PathStep{
				{
					Currency:      "USD",
					MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
				},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with account and mpt_issuance_id",
			input: []PathStep{
				{
					Account:       "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
					MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
				},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with account, currency, and issuer",
			input: []PathStep{
				{
					Account:  "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
					Currency: "USD",
					Issuer:   "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW",
				},
			},
			expected: false,
		},
		{
			name: "fail - invalid second step after valid first step",
			input: []PathStep{
				{Account: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
				{Currency: "XRP", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with account and currency",
			input: []PathStep{
				{Account: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW", Currency: "USD"},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with account and issuer",
			input: []PathStep{
				{Account: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with currency XRP and issuer",
			input: []PathStep{
				{Currency: "XRP", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: false,
		},
		{
			name: "fail - invalid path with 40-zero hex XRP and issuer",
			input: []PathStep{
				{Currency: "0000000000000000000000000000000000000000", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: false,
		},
		{
			name: "fail - invalid multi-step path with 40-zero hex XRP and issuer in second step",
			input: []PathStep{
				{Currency: "USD"},
				{Currency: "0000000000000000000000000000000000000000", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: false,
		},
		{
			name: "fail - invalid multi-step path with XRP and issuer in second step",
			input: []PathStep{
				{Currency: "USD"},
				{Currency: "XRP", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: false,
		},
		{
			name: "pass - valid path with mixed-case currency xrP and issuer",
			input: []PathStep{
				{Currency: "xrP", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			},
			expected: true,
		},
		{
			name:     "fail - empty path",
			input:    []PathStep{},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := IsPath(tt.input)
			require.Equal(t, tt.expected, ok, "unexpected IsPath result: err=%v", err)
			if !tt.expected {
				require.ErrorIs(t, err, ErrInvalidPathStepCombination)
			} else {
				require.NoError(t, err)
			}
		})
	}

	t.Run("error context includes failing step index and wrapped classic address error", func(t *testing.T) {
		ok, err := IsPath([]PathStep{
			{Account: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
			{
				MPTIssuanceID: "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
				Issuer:        types.Address(taggedIssuerXAddr),
			},
		})
		require.False(t, ok)
		require.ErrorIs(t, err, ErrInvalidPathStepCombination)
		require.ErrorIs(t, err, addresscodec.ErrInvalidClassicAddress)
		require.ErrorContains(t, err, "path step 1")
	})
}

func TestIsPaths(t *testing.T) {
	tests := []struct {
		name     string
		input    [][]PathStep
		expected bool
	}{
		{
			name: "pass - valid paths with single path and single step",
			input: [][]PathStep{
				{
					{Account: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
				},
			},
			expected: true,
		},
		{
			name: "pass - valid paths with multiple paths and steps",
			input: [][]PathStep{
				{
					{Account: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
					{Currency: "USD"},
				},
				{
					{Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
					{Currency: "EUR", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
				},
			},
			expected: true,
		},
		{
			name: "fail - invalid paths with empty path",
			input: [][]PathStep{
				{},
			},
			expected: false,
		},
		{
			name: "fail - invalid paths with empty path step",
			input: [][]PathStep{
				{
					{},
				},
			},
			expected: false,
		},
		{
			name: "fail - invalid paths with invalid path step, account and currency cannot be together",
			input: [][]PathStep{
				{
					{Account: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW", Currency: "USD"},
				},
			},
			expected: false,
		},
		{
			name: "fail - invalid paths with invalid path step having currency XRP and issuer",
			input: [][]PathStep{
				{
					{Currency: "XRP", Issuer: "r4ES5Mmnz4HGbu2asdicuECBaBWo4knhXW"},
				},
			},
			expected: false,
		},
		{
			name:     "fail - empty paths",
			input:    [][]PathStep{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ok, err := IsPaths(tt.input); ok != tt.expected {
				t.Errorf("Expected IsPaths to return %v, but got %v with error: %v", tt.expected, ok, err)
			}
		})
	}
}

func TestIsNonZeroDomainID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		syntax  bool
		nonzero bool
	}{
		{"zero", strings.Repeat("0", 64), true, false},
		{"nonzero first digit", "1" + strings.Repeat("0", 63), true, true},
		{"nonzero last digit", strings.Repeat("0", 63) + "1", true, true},
		{"uppercase", strings.Repeat("AB", 32), true, true},
		{"lowercase", strings.Repeat("ab", 32), true, true},
		{"mixed case", strings.Repeat("aB", 32), true, true},
		{"empty", "", false, false},
		{"too short", strings.Repeat("A", 63), false, false},
		{"too long", strings.Repeat("A", 65), false, false},
		{"nonhex", strings.Repeat("G", 64), false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.syntax, IsDomainID(tt.id))
			require.Equal(t, tt.nonzero, IsNonZeroDomainID(tt.id))
		})
	}
}

func TestIsDomainID(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "pass - valid 64 character DomainID",
			input:    "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			expected: true,
		},
		{
			name:     "fail - too short DomainID",
			input:    "1234567890abcdef",
			expected: false,
		},
		{
			name:     "fail - too long DomainID",
			input:    "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef12",
			expected: false,
		},
		{
			name:     "fail - empty DomainID",
			input:    "",
			expected: false,
		},
		{
			name:     "pass - valid DomainID with all uppercase hex",
			input:    "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF",
			expected: true,
		},
		{
			name:     "pass - valid DomainID with mixed case hex",
			input:    "1234567890abcDEF1234567890ABcdef1234567890ABcdef1234567890ABcdef",
			expected: true,
		},
		{
			name:     "pass - valid DomainID with all numbers",
			input:    "1234567890123456789012345678901234567890123456789012345678901234",
			expected: true,
		},
		{
			name:     "pass - valid DomainID with all letters",
			input:    "abcdefabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcd",
			expected: true,
		},
		{
			name:     "fail - 64 character non-hex DomainID",
			input:    "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := IsDomainID(tt.input); result != tt.expected {
				t.Errorf("Expected IsDomainID to return %v, but got %v", tt.expected, result)
			}
		})
	}
}

func TestIsHex256(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "pass - valid 64 character hex",
			input:    "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			expected: true,
		},
		{
			name:     "pass - valid 64 character uppercase hex",
			input:    "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF",
			expected: true,
		},
		{
			name:     "pass - valid 64 character mixed-case hex",
			input:    "1234567890AbCdEf1234567890aBcDeF1234567890ABcdef1234567890abCDEF",
			expected: true,
		},
		{
			name:     "fail - empty",
			input:    "",
			expected: false,
		},
		{
			name:     "fail - short hex",
			input:    "ABC123",
			expected: false,
		},
		{
			name:     "fail - 64 character non-hex",
			input:    "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := IsHex256(tt.input); result != tt.expected {
				t.Errorf("Expected IsHex256 to return %v, but got %v", tt.expected, result)
			}
		})
	}
}

func TestIsMPTokenIssuer(t *testing.T) {
	// The trailing 20 bytes of a well-formed issuance ID are the issuer AccountID.
	const (
		issuanceID = "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8"
		issuer     = types.Address("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh")
		nonIssuer  = types.Address("rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD")
	)

	tests := []struct {
		name       string
		issuanceID string
		address    types.Address
		want       bool
	}{
		{name: "issuer matches", issuanceID: issuanceID, address: issuer, want: true},
		{name: "other account does not match", issuanceID: issuanceID, address: nonIssuer},
		{name: "invalid issuance ID", issuanceID: "ABCD", address: issuer},
		{name: "invalid address", issuanceID: issuanceID, address: types.Address("not-an-address")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, IsMPTokenIssuer(test.issuanceID, test.address))
		})
	}
}

func TestIsOptionalHexBlob(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "empty", input: "", want: true},
		{name: "even-length uppercase hex", input: "ABCD", want: true},
		{name: "even-length lowercase hex", input: "abcd01", want: true},
		{name: "odd-length hex", input: "ABC"},
		{name: "non-hex", input: "ZZZZ"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, isOptionalHexBlob(test.input))
		})
	}
}

func TestIsHexBlobUpTo(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxBytes int
		want     bool
	}{
		{name: "valid one byte", input: "00", maxBytes: 1, want: true},
		{name: "valid at maxBytes mixed case", input: "0aBc", maxBytes: 2, want: true},
		{name: "over maxBytes", input: "0aBcDe", maxBytes: 2},
		{name: "empty", input: "", maxBytes: 2},
		{name: "odd length hex", input: "ABC", maxBytes: 2},
		{name: "non-hex", input: "zzzz", maxBytes: 2},
		{name: "zero maxBytes", input: "00", maxBytes: 0},
		{name: "negative maxBytes", input: "00", maxBytes: -1},
		{name: "maxBytes MaxInt", input: "00", maxBytes: math.MaxInt, want: true},
		{name: "maxBytes over MaxInt/2", input: "00", maxBytes: math.MaxInt/2 + 1, want: true},
		{name: "maxBytes below MinInt/2", input: "00", maxBytes: math.MinInt/2 - 1},
		{name: "maxBytes MinInt", input: "00", maxBytes: math.MinInt},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, isHexBlobUpTo(test.input, test.maxBytes))
		})
	}
}
