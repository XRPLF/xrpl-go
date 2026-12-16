package transaction

import (
	"encoding/json"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestUNLModify_TxType(t *testing.T) {
	var tx Tx = &UNLModify{}
	require.Equal(t, UNLModifyTx, tx.TxType())
}

func TestUNLModify_Flatten(t *testing.T) {
	const validator = "EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539"
	disablingOne := uint8(1)
	disablingZero := uint8(0)

	tests := []struct {
		name     string
		tx       *UNLModify
		expected FlatTransaction
	}{
		{
			name: "pass - disabling validator with empty Account",
			tx: &UNLModify{
				BaseTx: BaseTx{
					Account:         "",
					TransactionType: UNLModifyTx,
				},
				LedgerSequence:     67850752,
				UNLModifyDisabling: &disablingOne,
				UNLModifyValidator: validator,
			},
			expected: FlatTransaction{
				"Account":            "",
				"Fee":                "0",
				"LedgerSequence":     uint32(67850752),
				"Sequence":           uint32(0),
				"SigningPubKey":      "",
				"TransactionType":    "UNLModify",
				"UNLModifyDisabling": uint8(1),
				"UNLModifyValidator": validator,
			},
		},
		{
			name: "pass - re-enabling validator (UNLModifyDisabling == 0) with ACCOUNT_ZERO",
			tx: &UNLModify{
				BaseTx: BaseTx{
					Account:         testAddrZero,
					TransactionType: UNLModifyTx,
				},
				LedgerSequence:     67850752,
				UNLModifyDisabling: &disablingZero,
				UNLModifyValidator: validator,
			},
			expected: FlatTransaction{
				"Account":            string(testAddrZero),
				"Fee":                "0",
				"LedgerSequence":     uint32(67850752),
				"Sequence":           uint32(0),
				"SigningPubKey":      "",
				"TransactionType":    "UNLModify",
				"UNLModifyDisabling": uint8(0),
				"UNLModifyValidator": validator,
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
			// binary-codec decodes UNLModify's default STAccount as "" and UInt8 as int.
			require.Empty(t, decoded["Account"])
			require.Equal(t, int(*tc.tx.UNLModifyDisabling), decoded["UNLModifyDisabling"])
			require.Equal(t, validator, decoded["UNLModifyValidator"])
		})
	}
}

func TestUNLModify_JSONRoundTrip(t *testing.T) {
	raw := `{"Account":"","Fee":"0","LedgerSequence":67850752,"Sequence":0,"SigningPubKey":"","TransactionType":"UNLModify","UNLModifyDisabling":0,"UNLModifyValidator":"EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539"}`
	var tx UNLModify
	require.NoError(t, json.Unmarshal([]byte(raw), &tx))

	valid, err := tx.Validate()
	require.NoError(t, err)
	require.True(t, valid)
	require.NotNil(t, tx.UNLModifyDisabling)
	require.Equal(t, uint8(0), *tx.UNLModifyDisabling)
	require.Equal(t, uint32(67850752), tx.LedgerSequence)

	marshaled, err := json.Marshal(&tx)
	require.NoError(t, err)
	require.JSONEq(t, raw, string(marshaled))

	t.Run("missing or null UNLModifyDisabling does not become 0", func(t *testing.T) {
		for _, payload := range []string{
			`{"Account":"","Fee":"0","LedgerSequence":67850752,"Sequence":0,"SigningPubKey":"","TransactionType":"UNLModify","UNLModifyValidator":"EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539"}`,
			`{"Account":"","Fee":"0","LedgerSequence":67850752,"Sequence":0,"SigningPubKey":"","TransactionType":"UNLModify","UNLModifyDisabling":null,"UNLModifyValidator":"EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539"}`,
		} {
			var missingTx UNLModify
			require.NoError(t, json.Unmarshal([]byte(payload), &missingTx))
			require.Nil(t, missingTx.UNLModifyDisabling)
			require.NotContains(t, missingTx.Flatten(), "UNLModifyDisabling")
			ok, err := missingTx.Validate()
			require.False(t, ok)
			require.ErrorIs(t, err, ErrInvalidUNLModifyDisabling)
		}
	})

	t.Run("decodes PreviousTxnID for inspection and rejects it in Validate", func(t *testing.T) {
		rawPrev := `{"Account":"","Fee":"0","LedgerSequence":67850752,"PreviousTxnID":"0000000000000000000000000000000000000000000000000000000000000001","Sequence":0,"SigningPubKey":"","TransactionType":"UNLModify","UNLModifyDisabling":1,"UNLModifyValidator":"EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539"}`
		var prevTx UNLModify
		require.NoError(t, json.Unmarshal([]byte(rawPrev), &prevTx))
		require.Equal(t, types.Hash256("0000000000000000000000000000000000000000000000000000000000000001"), prevTx.PreviousTxnID)

		ok, err := prevTx.Validate()
		require.False(t, ok)
		require.ErrorIs(t, err, ErrPseudoTransactionPreviousTxnID)
		require.ErrorIs(t, err, ErrPseudoTransactionNonZeroSequence)

		marshaled, err := json.Marshal(&prevTx)
		require.NoError(t, err)
		require.JSONEq(t, rawPrev, string(marshaled))
	})
}

func TestUNLModify_Validate(t *testing.T) {
	const (
		validatorEd25519 = "EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539"
		validatorSecp02  = "02B6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539"
		validatorSecp03  = "03B6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539"
		validatorBadPfx  = "04B6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539"
	)
	xAddrZero := xAddr(t, testAddrZero, 0, false)

	validTx := func() UNLModify {
		disabling := uint8(1)
		return UNLModify{
			BaseTx: BaseTx{
				Account:         "",
				TransactionType: UNLModifyTx,
			},
			LedgerSequence:     67850752,
			UNLModifyDisabling: &disabling,
			UNLModifyValidator: validatorEd25519,
		}
	}

	tests := []struct {
		name         string
		mutate       func(*UNLModify)
		expectedErr  error
		expectedErr2 error
	}{
		{name: "pass - empty Account and Ed25519 validator"},
		{name: "pass - ACCOUNT_ZERO and secp256k1 02 validator", mutate: func(tx *UNLModify) {
			zero := uint8(0)
			tx.Account = testAddrZero
			tx.UNLModifyDisabling = &zero
			tx.UNLModifyValidator = validatorSecp02
		}},
		{name: "pass - secp256k1 03 validator", mutate: func(tx *UNLModify) {
			tx.UNLModifyValidator = validatorSecp03
		}},
		{name: "pass - Change.cpp flags mask allowed", mutate: func(tx *UNLModify) {
			tx.Flags = types.TfFullyCanonicalSig | TfGotMajority | TfLostMajority
		}},
		{
			name:        "fail - wrong TransactionType",
			mutate:      func(tx *UNLModify) { tx.TransactionType = PaymentTx },
			expectedErr: ErrInvalidTransactionType,
		},
		{
			name:        "fail - TfInnerBatchTxn flag rejected",
			mutate:      func(tx *UNLModify) { tx.Flags = types.TfInnerBatchTxn },
			expectedErr: ErrInvalidFlags,
		},
		{
			name:        "fail - unknown flag rejected",
			mutate:      func(tx *UNLModify) { tx.Flags = 0x00040000 },
			expectedErr: ErrInvalidFlags,
		},
		{
			name:        "fail - non-zero Account",
			mutate:      func(tx *UNLModify) { tx.Account = testAddrAccount },
			expectedErr: ErrPseudoTransactionNonZeroAccount,
		},
		{
			name:        "fail - X-address encoding of ACCOUNT_ZERO rejected",
			mutate:      func(tx *UNLModify) { tx.Account = xAddrZero },
			expectedErr: ErrPseudoTransactionNonZeroAccount,
		},
		{
			name:        "fail - non-zero Fee",
			mutate:      func(tx *UNLModify) { tx.Fee = types.XRPCurrencyAmount(10) },
			expectedErr: ErrPseudoTransactionNonZeroFee,
		},
		{
			name:        "fail - non-zero Sequence",
			mutate:      func(tx *UNLModify) { tx.Sequence = 1 },
			expectedErr: ErrPseudoTransactionNonZeroSequence,
		},
		{
			name: "fail - carries PreviousTxnID",
			mutate: func(tx *UNLModify) {
				tx.PreviousTxnID = "0000000000000000000000000000000000000000000000000000000000000001"
			},
			expectedErr: ErrPseudoTransactionPreviousTxnID,
		},
		{
			name:        "fail - carries signature",
			mutate:      func(tx *UNLModify) { tx.TxnSignature = "AABB" },
			expectedErr: ErrPseudoTransactionSigned,
		},
		{
			name:        "fail - empty non-nil Signers rejected",
			mutate:      func(tx *UNLModify) { tx.Signers = []types.Signer{} },
			expectedErr: ErrPseudoTransactionSigned,
		},
		{
			name:        "fail - missing LedgerSequence",
			mutate:      func(tx *UNLModify) { tx.LedgerSequence = 0 },
			expectedErr: ErrMissingLedgerSequence,
		},
		{
			name:        "fail - missing UNLModifyDisabling",
			mutate:      func(tx *UNLModify) { tx.UNLModifyDisabling = nil },
			expectedErr: ErrInvalidUNLModifyDisabling,
		},
		{
			name: "fail - UNLModifyDisabling > 1",
			mutate: func(tx *UNLModify) {
				v := uint8(2)
				tx.UNLModifyDisabling = &v
			},
			expectedErr: ErrInvalidUNLModifyDisabling,
		},
		{
			name:         "fail - missing UNLModifyValidator",
			mutate:       func(tx *UNLModify) { tx.UNLModifyValidator = "" },
			expectedErr:  ErrInvalidUNLModifyValidator,
			expectedErr2: ErrInvalidHexPublicKey,
		},
		{
			name:         "fail - wrong length hex UNLModifyValidator",
			mutate:       func(tx *UNLModify) { tx.UNLModifyValidator = "ED1122" },
			expectedErr:  ErrInvalidUNLModifyValidator,
			expectedErr2: ErrInvalidHexPublicKey,
		},
		{
			name:         "fail - invalid prefix 33-byte UNLModifyValidator",
			mutate:       func(tx *UNLModify) { tx.UNLModifyValidator = validatorBadPfx },
			expectedErr:  ErrInvalidUNLModifyValidator,
			expectedErr2: ErrInvalidHexPublicKey,
		},
		{
			name: "fail - non-hex 66-char UNLModifyValidator",
			mutate: func(tx *UNLModify) {
				tx.UNLModifyValidator = "ED" + "ZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZ"
			},
			expectedErr:  ErrInvalidUNLModifyValidator,
			expectedErr2: ErrInvalidHexPublicKey,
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
				if tc.expectedErr2 != nil {
					require.ErrorIs(t, err, tc.expectedErr2)
				}
				return
			}
			require.NoError(t, err)
			require.True(t, valid)
		})
	}
}

func TestUNLModify_EmptyAccountExemptionDoesNotEscape(t *testing.T) {
	offerCancel := OfferCancel{
		BaseTx: BaseTx{
			TransactionType: UNLModifyTx,
		},
		OfferSequence: 1,
	}
	valid, err := offerCancel.Validate()
	require.False(t, valid)
	require.ErrorIs(t, err, ErrInvalidAccount)

	base := BaseTx{
		TransactionType: UNLModifyTx,
	}
	valid, err = base.Validate()
	require.False(t, valid)
	require.ErrorIs(t, err, ErrInvalidAccount)
}
