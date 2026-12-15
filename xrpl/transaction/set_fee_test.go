package transaction

import (
	"encoding/json"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl/currency"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestSetFee_TxType(t *testing.T) {
	var tx Tx = &SetFee{}
	require.Equal(t, SetFeeTx, tx.TxType())
}

func TestSetFee_Flatten(t *testing.T) {
	refFeeUnits := uint32(10)
	reserveBase := uint32(20000000)
	reserveInc := uint32(5000000)
	zeroU32 := uint32(0)

	ledgerSeq := uint32(86000000)
	gasLimit := uint32(100)
	bytecodeSizeLimit := uint32(1024)
	gasPrice := uint32(100000)

	baseFeeDrops := types.XRPCurrencyAmount(10)
	reserveBaseDrops := types.XRPCurrencyAmount(10000000)
	reserveIncDrops := types.XRPCurrencyAmount(2000000)

	tests := []struct {
		name     string
		tx       *SetFee
		expected FlatTransaction
	}{
		{
			name: "pass - legacy pre-XRPFees SetFee",
			tx: &SetFee{
				BaseTx: BaseTx{
					Account:         testAddrZero,
					TransactionType: SetFeeTx,
				},
				BaseFee:           "000000000000000A",
				ReferenceFeeUnits: &refFeeUnits,
				ReserveBase:       &reserveBase,
				ReserveIncrement:  &reserveInc,
			},
			expected: FlatTransaction{
				"Account":           string(testAddrZero),
				"BaseFee":           "000000000000000A",
				"Fee":               "0",
				"ReferenceFeeUnits": uint32(10),
				"ReserveBase":       uint32(20000000),
				"ReserveIncrement":  uint32(5000000),
				"Sequence":          uint32(0),
				"SigningPubKey":     "",
				"TransactionType":   "SetFee",
			},
		},
		{
			name: "pass - legacy SetFee preserves explicit zero values",
			tx: &SetFee{
				BaseTx: BaseTx{
					Account:         testAddrZero,
					TransactionType: SetFeeTx,
				},
				BaseFee:           "000000000000000A",
				ReferenceFeeUnits: &zeroU32,
				ReserveBase:       &zeroU32,
				ReserveIncrement:  &zeroU32,
			},
			expected: FlatTransaction{
				"Account":           string(testAddrZero),
				"BaseFee":           "000000000000000A",
				"Fee":               "0",
				"ReferenceFeeUnits": uint32(0),
				"ReserveBase":       uint32(0),
				"ReserveIncrement":  uint32(0),
				"Sequence":          uint32(0),
				"SigningPubKey":     "",
				"TransactionType":   "SetFee",
			},
		},
		{
			name: "pass - post-XRPFees SetFee",
			tx: &SetFee{
				BaseTx: BaseTx{
					Account:         testAddrZero,
					TransactionType: SetFeeTx,
				},
				LedgerSequence:        &ledgerSeq,
				BaseFeeDrops:          &baseFeeDrops,
				ReserveBaseDrops:      &reserveBaseDrops,
				ReserveIncrementDrops: &reserveIncDrops,
			},
			expected: FlatTransaction{
				"Account":               string(testAddrZero),
				"BaseFeeDrops":          "10",
				"Fee":                   "0",
				"LedgerSequence":        uint32(86000000),
				"ReserveBaseDrops":      "10000000",
				"ReserveIncrementDrops": "2000000",
				"Sequence":              uint32(0),
				"SigningPubKey":         "",
				"TransactionType":       "SetFee",
			},
		},
		{
			name: "pass - post-XRPFees SetFee with explicit zero LedgerSequence and SmartEscrow fields",
			tx: &SetFee{
				BaseTx: BaseTx{
					Account:         testAddrZero,
					TransactionType: SetFeeTx,
				},
				LedgerSequence:        &zeroU32,
				BaseFeeDrops:          &baseFeeDrops,
				ReserveBaseDrops:      &reserveBaseDrops,
				ReserveIncrementDrops: &reserveIncDrops,
				GasLimit:              &gasLimit,
				BytecodeSizeLimit:     &bytecodeSizeLimit,
				GasPrice:              &gasPrice,
			},
			expected: FlatTransaction{
				"Account":               string(testAddrZero),
				"BaseFeeDrops":          "10",
				"BytecodeSizeLimit":     uint32(1024),
				"Fee":                   "0",
				"GasLimit":              uint32(100),
				"GasPrice":              uint32(100000),
				"LedgerSequence":        uint32(0),
				"ReserveBaseDrops":      "10000000",
				"ReserveIncrementDrops": "2000000",
				"Sequence":              uint32(0),
				"SigningPubKey":         "",
				"TransactionType":       "SetFee",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			flat := tc.tx.Flatten()
			require.Equal(t, tc.expected, flat)

			encoded, err := binarycodec.Encode(flat)
			require.NoError(t, err)
			decoded, err := binarycodec.Decode(encoded)
			require.NoError(t, err)
			require.Equal(t, map[string]any(flat), decoded)
		})
	}
}

func TestSetFee_JSONRoundTrip(t *testing.T) {
	t.Run("legacy including zero reserve", func(t *testing.T) {
		raw := `{"Account":"rrrrrrrrrrrrrrrrrrrrrhoLvTp","BaseFee":"000000000000000A","Fee":"0","ReferenceFeeUnits":10,"ReserveBase":0,"ReserveIncrement":0,"Sequence":0,"SigningPubKey":"","TransactionType":"SetFee"}`
		var tx SetFee
		require.NoError(t, json.Unmarshal([]byte(raw), &tx))

		valid, err := tx.Validate()
		require.NoError(t, err)
		require.True(t, valid)
		require.Nil(t, tx.LedgerSequence)
		require.Equal(t, "000000000000000A", tx.BaseFee)
		require.NotNil(t, tx.ReferenceFeeUnits)
		require.Equal(t, uint32(10), *tx.ReferenceFeeUnits)
		require.NotNil(t, tx.ReserveBase)
		require.Equal(t, uint32(0), *tx.ReserveBase)
		require.NotNil(t, tx.ReserveIncrement)
		require.Equal(t, uint32(0), *tx.ReserveIncrement)
		require.Nil(t, tx.BaseFeeDrops)

		marshaled, err := json.Marshal(&tx)
		require.NoError(t, err)
		require.JSONEq(t, raw, string(marshaled))
	})

	t.Run("XRPFees with explicit zero LedgerSequence and SmartEscrow fields matches raw wire encoding", func(t *testing.T) {
		raw := `{"Account":"rrrrrrrrrrrrrrrrrrrrrhoLvTp","BaseFeeDrops":"10","BytecodeSizeLimit":1024,"Fee":"0","GasLimit":100,"GasPrice":100000,"LedgerSequence":0,"ReserveBaseDrops":"10000000","ReserveIncrementDrops":"2000000","Sequence":0,"SigningPubKey":"","TransactionType":"SetFee"}`
		var rawMap map[string]any
		require.NoError(t, json.Unmarshal([]byte(raw), &rawMap))
		wantEncoded, err := binarycodec.Encode(rawMap)
		require.NoError(t, err)

		var tx SetFee
		require.NoError(t, json.Unmarshal([]byte(raw), &tx))

		valid, err := tx.Validate()
		require.NoError(t, err)
		require.True(t, valid)
		require.NotNil(t, tx.LedgerSequence)
		require.Equal(t, uint32(0), *tx.LedgerSequence)
		require.NotNil(t, tx.BaseFeeDrops)
		require.Equal(t, types.XRPCurrencyAmount(10), *tx.BaseFeeDrops)
		require.Equal(t, types.XRPCurrencyAmount(10000000), *tx.ReserveBaseDrops)
		require.Equal(t, types.XRPCurrencyAmount(2000000), *tx.ReserveIncrementDrops)
		require.NotNil(t, tx.GasLimit)
		require.Equal(t, uint32(100), *tx.GasLimit)
		require.NotNil(t, tx.BytecodeSizeLimit)
		require.Equal(t, uint32(1024), *tx.BytecodeSizeLimit)
		require.NotNil(t, tx.GasPrice)
		require.Equal(t, uint32(100000), *tx.GasPrice)

		gotEncoded, err := binarycodec.Encode(tx.Flatten())
		require.NoError(t, err)
		require.Equal(t, wantEncoded, gotEncoded)

		marshaled, err := json.Marshal(tx)
		require.NoError(t, err)
		require.JSONEq(t, raw, string(marshaled))
	})

	t.Run("rejects PreviousTxnID on unmarshal", func(t *testing.T) {
		raw := `{"Account":"rrrrrrrrrrrrrrrrrrrrrhoLvTp","BaseFeeDrops":"10","Fee":"0","PreviousTxnID":"0000000000000000000000000000000000000000000000000000000000000001","ReserveBaseDrops":"10000000","ReserveIncrementDrops":"2000000","Sequence":0,"SigningPubKey":"","TransactionType":"SetFee"}`
		var tx SetFee
		err := json.Unmarshal([]byte(raw), &tx)
		require.ErrorIs(t, err, ErrPseudoTransactionPreviousTxnID)
	})

	t.Run("replaces receiver atomically on reuse and leaves receiver unchanged on error or null", func(t *testing.T) {
		legacyRaw := `{"Account":"rrrrrrrrrrrrrrrrrrrrrhoLvTp","BaseFee":"000000000000000A","Fee":"0","ReferenceFeeUnits":10,"ReserveBase":20000000,"ReserveIncrement":5000000,"Sequence":0,"SigningPubKey":"","TransactionType":"SetFee"}`
		dropsRaw := `{"Account":"rrrrrrrrrrrrrrrrrrrrrhoLvTp","BaseFeeDrops":"10","Fee":"0","ReserveBaseDrops":"10000000","ReserveIncrementDrops":"2000000","Sequence":0,"SigningPubKey":"","TransactionType":"SetFee"}`

		var tx SetFee
		require.NoError(t, json.Unmarshal([]byte(legacyRaw), &tx))
		require.Equal(t, "000000000000000A", tx.BaseFee)

		// Reusing tx for a post-XRPFees SetFee must clear legacy fields atomically.
		require.NoError(t, json.Unmarshal([]byte(dropsRaw), &tx))
		require.Empty(t, tx.BaseFee)
		require.Nil(t, tx.ReferenceFeeUnits)
		require.Nil(t, tx.ReserveBase)
		require.Nil(t, tx.ReserveIncrement)
		require.NotNil(t, tx.BaseFeeDrops)
		valid, err := tx.Validate()
		require.NoError(t, err)
		require.True(t, valid)

		// Failed decode must not partially mutate the receiver.
		before := tx
		err = json.Unmarshal([]byte(`{"Account":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","BaseFee":"000000000000000A","ReferenceFeeUnits":"not-a-uint32"}`), &tx)
		require.Error(t, err)
		require.Equal(t, before, tx)

		// Top-level null leaves the receiver unchanged.
		require.NoError(t, json.Unmarshal([]byte(`null`), &tx))
		require.Equal(t, before, tx)
	})
}

func TestSetFee_Validate(t *testing.T) {
	refFeeUnits := uint32(10)
	reserveBase := uint32(20000000)
	reserveInc := uint32(5000000)
	ledgerSeq := uint32(86000000)
	zeroU32 := uint32(0)
	gasLimitMax := maxSetFeeGasLimit
	gasLimitTooHigh := maxSetFeeGasLimit + 1
	bytecodeMax := maxSetFeeBytecodeSizeLimit
	bytecodeTooHigh := maxSetFeeBytecodeSizeLimit + 1
	gasPriceMin := minSetFeeGasPrice

	drops10 := types.XRPCurrencyAmount(10)
	drops0 := types.XRPCurrencyAmount(0)
	dropsMax := types.XRPCurrencyAmount(currency.MaxNativeDrops)
	dropsTooHigh := types.XRPCurrencyAmount(currency.MaxNativeDrops + 1)
	xAddrZero := xAddr(t, testAddrZero, 0, false)
	xAddrZeroTagged := xAddr(t, testAddrZero, 42, true)

	tests := []struct {
		name           string
		tx             SetFee
		expectedErr    error
		expectedErrSub string
	}{
		{
			name: "pass - legacy SetFee",
			tx: SetFee{
				BaseTx:            BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFee:           "000000000000000A",
				ReferenceFeeUnits: &refFeeUnits,
				ReserveBase:       &reserveBase,
				ReserveIncrement:  &reserveInc,
			},
		},
		{
			name: "pass - legacy SetFee with explicit zero values",
			tx: SetFee{
				BaseTx:            BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				LedgerSequence:    &zeroU32,
				BaseFee:           "000000000000000A",
				ReferenceFeeUnits: &zeroU32,
				ReserveBase:       &zeroU32,
				ReserveIncrement:  &zeroU32,
			},
		},
		{
			name: "pass - post-XRPFees SetFee with explicit zero SmartEscrow limits",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				LedgerSequence:        &zeroU32,
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops0,
				ReserveIncrementDrops: &drops0,
				GasLimit:              &zeroU32,
				BytecodeSizeLimit:     &zeroU32,
				GasPrice:              &gasPriceMin,
			},
		},
		{
			name: "fail - legacy SetFee combined with SmartEscrow fields",
			tx: SetFee{
				BaseTx:            BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFee:           "000000000000000A",
				ReferenceFeeUnits: &refFeeUnits,
				ReserveBase:       &reserveBase,
				ReserveIncrement:  &reserveInc,
				GasLimit:          &zeroU32,
				BytecodeSizeLimit: &zeroU32,
				GasPrice:          &gasPriceMin,
			},
			expectedErr: ErrSetFeeMixedFields,
		},
		{
			name: "pass - post-XRPFees SetFee including zero and max drops and max SmartEscrow bounds",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				LedgerSequence:        &ledgerSeq,
				BaseFeeDrops:          &dropsMax,
				ReserveBaseDrops:      &drops0,
				ReserveIncrementDrops: &drops0,
				GasLimit:              &gasLimitMax,
				BytecodeSizeLimit:     &bytecodeMax,
				GasPrice:              &gasPriceMin,
			},
		},
		{
			name: "pass - post-XRPFees SetFee with Change.cpp flags mask",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx, Flags: types.TfFullyCanonicalSig | TfGotMajority | TfLostMajority},
				LedgerSequence:        &ledgerSeq,
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
		},
		{
			name: "fail - wrong TransactionType",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: PaymentTx},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr: ErrInvalidTransactionType,
		},
		{
			name: "fail - TfInnerBatchTxn flag rejected",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx, Flags: types.TfInnerBatchTxn},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr: ErrInvalidFlags,
		},
		{
			name: "fail - unknown flag rejected",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx, Flags: 0x00040000},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr: ErrInvalidFlags,
		},
		{
			name: "fail - non-zero Account",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrAccount, TransactionType: SetFeeTx},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr: ErrPseudoTransactionNonZeroAccount,
		},
		{
			name: "fail - X-address encoding of ACCOUNT_ZERO rejected",
			tx: SetFee{
				BaseTx:                BaseTx{Account: xAddrZero, TransactionType: SetFeeTx},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr: ErrPseudoTransactionNonZeroAccount,
		},
		{
			name: "fail - tagged X-address encoding of ACCOUNT_ZERO rejected",
			tx: SetFee{
				BaseTx:                BaseTx{Account: xAddrZeroTagged, TransactionType: SetFeeTx},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr: ErrPseudoTransactionNonZeroAccount,
		},
		{
			name: "fail - non-zero Fee",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx, Fee: types.XRPCurrencyAmount(10)},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr: ErrPseudoTransactionNonZeroFee,
		},
		{
			name: "fail - empty non-nil Signers rejected",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx, Signers: []types.Signer{}},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr: ErrPseudoTransactionSigned,
		},
		{
			name: "fail - missing fee fields",
			tx: SetFee{
				BaseTx: BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
			},
			expectedErr: ErrSetFeeMissingFields,
		},
		{
			name: "fail - mixed legacy and XRPFees fields",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFee:               "000000000000000A",
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr: ErrSetFeeMixedFields,
		},
		{
			name: "fail - incomplete XRPFees drops fields",
			tx: SetFee{
				BaseTx:           BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFeeDrops:     &drops10,
				ReserveBaseDrops: &drops10,
			},
			expectedErr: ErrSetFeeMissingFields,
		},
		{
			name: "fail - BaseFeeDrops exceeds MaxNativeDrops",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFeeDrops:          &dropsTooHigh,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr:    ErrSetFeeDropsExceedsMax,
			expectedErrSub: "BaseFeeDrops=" + dropsTooHigh.String(),
		},
		{
			name: "fail - ReserveBaseDrops exceeds MaxNativeDrops",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &dropsTooHigh,
				ReserveIncrementDrops: &drops10,
			},
			expectedErr:    ErrSetFeeDropsExceedsMax,
			expectedErrSub: "ReserveBaseDrops=" + dropsTooHigh.String(),
		},
		{
			name: "fail - ReserveIncrementDrops exceeds MaxNativeDrops",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &dropsTooHigh,
			},
			expectedErr:    ErrSetFeeDropsExceedsMax,
			expectedErrSub: "ReserveIncrementDrops=" + dropsTooHigh.String(),
		},
		{
			name: "fail - partial SmartEscrow fields",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
				GasLimit:              &gasLimitMax,
				BytecodeSizeLimit:     &bytecodeMax,
			},
			expectedErr: ErrSetFeeMissingSmartEscrowFields,
		},
		{
			name: "fail - GasLimit exceeds max",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
				GasLimit:              &gasLimitTooHigh,
				BytecodeSizeLimit:     &bytecodeMax,
				GasPrice:              &gasPriceMin,
			},
			expectedErr: ErrSetFeeInvalidGasLimit,
		},
		{
			name: "fail - BytecodeSizeLimit exceeds max",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
				GasLimit:              &gasLimitMax,
				BytecodeSizeLimit:     &bytecodeTooHigh,
				GasPrice:              &gasPriceMin,
			},
			expectedErr: ErrSetFeeInvalidBytecodeSizeLimit,
		},
		{
			name: "fail - GasPrice below min (zero)",
			tx: SetFee{
				BaseTx:                BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFeeDrops:          &drops10,
				ReserveBaseDrops:      &drops10,
				ReserveIncrementDrops: &drops10,
				GasLimit:              &gasLimitMax,
				BytecodeSizeLimit:     &bytecodeMax,
				GasPrice:              &zeroU32,
			},
			expectedErr: ErrSetFeeInvalidGasPrice,
		},
		{
			name: "fail - legacy missing BaseFee",
			tx: SetFee{
				BaseTx:            BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				ReferenceFeeUnits: &refFeeUnits,
				ReserveBase:       &reserveBase,
				ReserveIncrement:  &reserveInc,
			},
			expectedErr: ErrSetFeeMissingFields,
		},
		{
			name: "fail - legacy missing ReserveIncrement",
			tx: SetFee{
				BaseTx:            BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFee:           "000000000000000A",
				ReferenceFeeUnits: &refFeeUnits,
				ReserveBase:       &reserveBase,
			},
			expectedErr: ErrSetFeeMissingFields,
		},
		{
			name: "fail - invalid BaseFee hex",
			tx: SetFee{
				BaseTx:            BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFee:           "NOTHEX",
				ReferenceFeeUnits: &refFeeUnits,
				ReserveBase:       &reserveBase,
				ReserveIncrement:  &reserveInc,
			},
			expectedErr: ErrSetFeeInvalidBaseFee,
		},
		{
			name: "fail - BaseFee longer than UInt64 hex",
			tx: SetFee{
				BaseTx:            BaseTx{Account: testAddrZero, TransactionType: SetFeeTx},
				BaseFee:           "00000000000000001",
				ReferenceFeeUnits: &refFeeUnits,
				ReserveBase:       &reserveBase,
				ReserveIncrement:  &reserveInc,
			},
			expectedErr: ErrSetFeeInvalidBaseFee,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			valid, err := tc.tx.Validate()
			if tc.expectedErr != nil {
				require.False(t, valid)
				require.ErrorIs(t, err, tc.expectedErr)
				if tc.expectedErrSub != "" {
					require.Contains(t, err.Error(), tc.expectedErrSub)
				}
				return
			}
			require.NoError(t, err)
			require.True(t, valid)
		})
	}
}
