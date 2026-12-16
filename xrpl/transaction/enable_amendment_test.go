package transaction

import (
	"encoding/json"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestEnableAmendment_TxType(t *testing.T) {
	var tx Tx = &EnableAmendment{}
	require.Equal(t, EnableAmendmentTx, tx.TxType())
}

func TestEnableAmendment_Flags(t *testing.T) {
	require.Equal(t, uint32(0x00010000), TfGotMajority)
	require.Equal(t, uint32(0x00020000), TfLostMajority)

	tx := &EnableAmendment{}
	tx.SetGotMajorityFlag()
	require.Equal(t, TfGotMajority, tx.Flags)

	tx = &EnableAmendment{}
	tx.SetLostMajorityFlag()
	require.Equal(t, TfLostMajority, tx.Flags)
}

func TestEnableAmendment_Flatten(t *testing.T) {
	const amendment types.Hash256 = "AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E"

	tests := []struct {
		name     string
		tx       *EnableAmendment
		expected FlatTransaction
	}{
		{
			name: "pass - mainnet EnableAmendment",
			tx: &EnableAmendment{
				BaseTx: BaseTx{
					Account:         testAddrZero,
					TransactionType: EnableAmendmentTx,
				},
				Amendment:      amendment,
				LedgerSequence: 84206081,
			},
			expected: FlatTransaction{
				"Account":         string(testAddrZero),
				"Amendment":       string(amendment),
				"Fee":             "0",
				"LedgerSequence":  uint32(84206081),
				"Sequence":        uint32(0),
				"SigningPubKey":   "",
				"TransactionType": "EnableAmendment",
			},
		},
		{
			name: "pass - with TfGotMajority flag",
			tx: &EnableAmendment{
				BaseTx: BaseTx{
					Account:         testAddrZero,
					TransactionType: EnableAmendmentTx,
					Flags:           TfGotMajority,
				},
				Amendment:      amendment,
				LedgerSequence: 84206081,
			},
			expected: FlatTransaction{
				"Account":         string(testAddrZero),
				"Amendment":       string(amendment),
				"Fee":             "0",
				"Flags":           TfGotMajority,
				"LedgerSequence":  uint32(84206081),
				"Sequence":        uint32(0),
				"SigningPubKey":   "",
				"TransactionType": "EnableAmendment",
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

func TestEnableAmendment_JSONRoundTrip(t *testing.T) {
	raw := `{"Account":"rrrrrrrrrrrrrrrrrrrrrhoLvTp","Amendment":"AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E","Fee":"0","Flags":65536,"LedgerSequence":84206081,"Sequence":0,"SigningPubKey":"","TransactionType":"EnableAmendment"}`
	var tx EnableAmendment
	require.NoError(t, json.Unmarshal([]byte(raw), &tx))

	valid, err := tx.Validate()
	require.NoError(t, err)
	require.True(t, valid)
	require.Equal(t, types.Hash256("AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E"), tx.Amendment)
	require.Equal(t, uint32(84206081), tx.LedgerSequence)
	require.Equal(t, TfGotMajority, tx.Flags)

	marshaledPtr, err := json.Marshal(&tx)
	require.NoError(t, err)
	require.JSONEq(t, raw, string(marshaledPtr))

	marshaledVal, err := json.Marshal(tx)
	require.NoError(t, err)
	require.JSONEq(t, raw, string(marshaledVal))

	t.Run("accepts extra RPC metadata fields on unmarshal", func(t *testing.T) {
		rawWithMeta := `{"Account":"rrrrrrrrrrrrrrrrrrrrrhoLvTp","Amendment":"AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E","Fee":"0","LedgerSequence":84206081,"Sequence":0,"SigningPubKey":"","TransactionType":"EnableAmendment","hash":"CA4562711E4679FE9317DD767871E90A404C7A8B84FAFD35EC2CF0231F1F6DAF","date":755000000,"ledger_index":84206081,"validated":true}`
		var metaTx EnableAmendment
		require.NoError(t, json.Unmarshal([]byte(rawWithMeta), &metaTx))
		ok, err := metaTx.Validate()
		require.NoError(t, err)
		require.True(t, ok)
	})

	t.Run("decodes PreviousTxnID for inspection and rejects it in Validate", func(t *testing.T) {
		rawWithPrev := `{"Account":"rrrrrrrrrrrrrrrrrrrrrhoLvTp","Amendment":"AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E","Fee":"0","LedgerSequence":84206081,"PreviousTxnID":"0000000000000000000000000000000000000000000000000000000000000001","Sequence":0,"SigningPubKey":"","TransactionType":"EnableAmendment"}`
		var prevTx EnableAmendment
		require.NoError(t, json.Unmarshal([]byte(rawWithPrev), &prevTx))
		require.Equal(t, types.Hash256("0000000000000000000000000000000000000000000000000000000000000001"), prevTx.PreviousTxnID)

		ok, err := prevTx.Validate()
		require.False(t, ok)
		require.ErrorIs(t, err, ErrPseudoTransactionPreviousTxnID)
		require.ErrorIs(t, err, ErrPseudoTransactionNonZeroSequence)

		marshaled, err := json.Marshal(&prevTx)
		require.NoError(t, err)
		require.JSONEq(t, rawWithPrev, string(marshaled))
	})

	t.Run("preserves empty Signers for Validate rejection", func(t *testing.T) {
		rawWithSigners := `{"Account":"rrrrrrrrrrrrrrrrrrrrrhoLvTp","Amendment":"AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E","Fee":"0","LedgerSequence":84206081,"Sequence":0,"Signers":[],"SigningPubKey":"","TransactionType":"EnableAmendment"}`
		var signedTx EnableAmendment
		require.NoError(t, json.Unmarshal([]byte(rawWithSigners), &signedTx))
		ok, err := signedTx.Validate()
		require.False(t, ok)
		require.ErrorIs(t, err, ErrPseudoTransactionSigned)
	})
}

func TestEnableAmendment_Validate(t *testing.T) {
	const amendment types.Hash256 = "AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E"
	xAddrZero := xAddr(t, testAddrZero, 0, false)
	xAddrZeroTagged := xAddr(t, testAddrZero, 42, true)

	validTx := func() EnableAmendment {
		return EnableAmendment{
			BaseTx: BaseTx{
				Account:         testAddrZero,
				TransactionType: EnableAmendmentTx,
			},
			Amendment:      amendment,
			LedgerSequence: 84206081,
		}
	}

	tests := []struct {
		name        string
		mutate      func(*EnableAmendment)
		expectedErr error
	}{
		{name: "pass - enable without flags"},
		{name: "pass - got majority", mutate: func(tx *EnableAmendment) { tx.SetGotMajorityFlag() }},
		{name: "pass - lost majority", mutate: func(tx *EnableAmendment) { tx.SetLostMajorityFlag() }},
		{
			name:        "fail - wrong TransactionType",
			mutate:      func(tx *EnableAmendment) { tx.TransactionType = PaymentTx },
			expectedErr: ErrInvalidTransactionType,
		},
		{
			name:        "fail - missing Account",
			mutate:      func(tx *EnableAmendment) { tx.Account = "" },
			expectedErr: ErrInvalidAccount,
		},
		{
			name:        "fail - non-zero Account",
			mutate:      func(tx *EnableAmendment) { tx.Account = testAddrAccount },
			expectedErr: ErrPseudoTransactionNonZeroAccount,
		},
		{
			name:        "fail - X-address encoding of ACCOUNT_ZERO rejected",
			mutate:      func(tx *EnableAmendment) { tx.Account = xAddrZero },
			expectedErr: ErrPseudoTransactionNonZeroAccount,
		},
		{
			name:        "fail - tagged X-address encoding of ACCOUNT_ZERO rejected",
			mutate:      func(tx *EnableAmendment) { tx.Account = xAddrZeroTagged },
			expectedErr: ErrPseudoTransactionNonZeroAccount,
		},
		{
			name:        "fail - non-zero Fee",
			mutate:      func(tx *EnableAmendment) { tx.Fee = types.XRPCurrencyAmount(10) },
			expectedErr: ErrPseudoTransactionNonZeroFee,
		},
		{
			name:        "fail - non-zero Sequence",
			mutate:      func(tx *EnableAmendment) { tx.Sequence = 1 },
			expectedErr: ErrPseudoTransactionNonZeroSequence,
		},
		{
			name: "fail - carries PreviousTxnID",
			mutate: func(tx *EnableAmendment) {
				tx.PreviousTxnID = "0000000000000000000000000000000000000000000000000000000000000001"
			},
			expectedErr: ErrPseudoTransactionPreviousTxnID,
		},
		{
			name:        "fail - carries SigningPubKey",
			mutate:      func(tx *EnableAmendment) { tx.SigningPubKey = "ED01" },
			expectedErr: ErrPseudoTransactionSigned,
		},
		{
			name:        "fail - carries TxnSignature",
			mutate:      func(tx *EnableAmendment) { tx.TxnSignature = "AABB" },
			expectedErr: ErrPseudoTransactionSigned,
		},
		{
			name:        "fail - carries empty non-nil Signers",
			mutate:      func(tx *EnableAmendment) { tx.Signers = []types.Signer{} },
			expectedErr: ErrPseudoTransactionSigned,
		},
		{
			name:        "fail - malformed Signers entry reports ErrPseudoTransactionSigned before signer validation",
			mutate:      func(tx *EnableAmendment) { tx.Signers = []types.Signer{{}} },
			expectedErr: ErrPseudoTransactionSigned,
		},
		{
			name: "fail - SigningPubKey takes precedence over non-zero Sequence (Change.cpp order)",
			mutate: func(tx *EnableAmendment) {
				tx.SigningPubKey = "ED01"
				tx.Sequence = 1
			},
			expectedErr: ErrPseudoTransactionSigned,
		},
		{
			name:        "fail - both majority flags set",
			mutate:      func(tx *EnableAmendment) { tx.Flags = TfGotMajority | TfLostMajority },
			expectedErr: ErrInvalidFlags,
		},
		{
			name:        "fail - unknown flag",
			mutate:      func(tx *EnableAmendment) { tx.Flags = 0x00040000 },
			expectedErr: ErrInvalidFlags,
		},
		{
			name:        "fail - TfInnerBatchTxn flag rejected",
			mutate:      func(tx *EnableAmendment) { tx.Flags = types.TfInnerBatchTxn },
			expectedErr: ErrInvalidFlags,
		},
		{
			name:        "fail - missing Amendment",
			mutate:      func(tx *EnableAmendment) { tx.Amendment = "" },
			expectedErr: ErrInvalidAmendment,
		},
		{
			name:        "fail - invalid Amendment length",
			mutate:      func(tx *EnableAmendment) { tx.Amendment = "ABCD" },
			expectedErr: ErrInvalidAmendment,
		},
		{
			name:        "fail - missing LedgerSequence",
			mutate:      func(tx *EnableAmendment) { tx.LedgerSequence = 0 },
			expectedErr: ErrMissingLedgerSequence,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tx := validTx()
			if tc.mutate != nil {
				tc.mutate(&tx)
			}
			valid, err := tx.Validate()
			if tc.expectedErr != nil {
				require.False(t, valid)
				require.ErrorIs(t, err, tc.expectedErr)
				return
			}
			require.NoError(t, err)
			require.True(t, valid)
		})
	}
}
