package hash

import (
	"encoding/hex"
	"encoding/json"
	"maps"
	"strconv"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

const (
	testPublicKey = "ED5F5AC8B98974A3CA843326D9B88CEBD0560177B973EE0B149F782CFAA06DC66A"
	testSignature = "30440220702ABC11419AD4940969CC32EB4D1BFDBFCA651F064F30D6E1646D74FBFC493902204E5B451B447B0F69904127F04FE71634BD825A8970B9467871DA89EEC4B021F8"
	testAccount   = "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH"
	testSigner    = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
)

func TestErrMissingSignatureAliasesErrNonSignedTransaction(t *testing.T) {
	require.ErrorIs(t, ErrNonSignedTransaction, ErrMissingSignature)
}

func TestTxSigning(t *testing.T) {
	paymentTx := map[string]any{
		"TransactionType": "Payment",
		"Account":         testAccount,
		"Destination":     testSigner,
		"Amount":          "1000000",
		"Fee":             "12",
		"Sequence":        uint32(1),
	}

	signedPaymentTx := maps.Clone(paymentTx)
	signedPaymentTx["TxnSignature"] = testSignature
	signedPaymentTx["Signers"] = []map[string]any{
		{
			"Signer": map[string]any{
				"Account":       testSigner,
				"SigningPubKey": testPublicKey,
				"TxnSignature":  testSignature,
			},
		},
	}

	// Independent reference: binarycodec.EncodeForSigning prepends STX\0 (0x53545800).
	signingHex, err := binarycodec.EncodeForSigning(paymentTx)
	require.NoError(t, err)
	signingBytes, err := hex.DecodeString(signingHex)
	require.NoError(t, err)
	independentHash := hexutil.EncodeToUpperHex(crypto.Sha512Half(signingBytes))

	const pinnedPaymentSigningHash = "C11AE5541D537C3AAF0C23BD56EF393C1BCCD270597AE1F319A0707DD3994684"

	deliverMaxOnlyTx := maps.Clone(paymentTx)
	delete(deliverMaxOnlyTx, "Amount")
	deliverMaxOnlyTx["DeliverMax"] = "1000000"

	changedDeliverMaxTx := maps.Clone(deliverMaxOnlyTx)
	changedDeliverMaxTx["DeliverMax"] = "2000000"

	conflictingDeliverMaxTx := maps.Clone(paymentTx)
	conflictingDeliverMaxTx["DeliverMax"] = "2000000"

	tests := []struct {
		name      string
		tx        map[string]any
		want      string
		wantErr   error
		wantError bool
	}{
		{
			name: "pass - unsigned tx matches EncodeForSigning SHA-512Half",
			tx:   paymentTx,
			want: pinnedPaymentSigningHash,
		},
		{
			name: "pass - non-signing fields such as TxnSignature and Signers are excluded",
			tx:   signedPaymentTx,
			want: pinnedPaymentSigningHash,
		},
		{
			name: "pass - API v2 Payment with DeliverMax only matches Amount digest",
			tx:   deliverMaxOnlyTx,
			want: pinnedPaymentSigningHash,
		},
		{
			name:    "fail - API v2 Payment with conflicting Amount and DeliverMax",
			tx:      conflictingDeliverMaxTx,
			wantErr: ErrAmountAndDeliverMaxMustBeIdentical,
		},
		{
			name:    "fail - nil transaction",
			tx:      nil,
			wantErr: ErrNilTransaction,
		},
		{
			name: "fail - invalid field value",
			tx: map[string]any{
				"TransactionType": "Payment",
				"Account":         "not-an-address",
			},
			wantError: true,
		},
		{
			name: "pass - known RPC response envelope fields are stripped",
			tx: map[string]any{
				"TransactionType": "Payment",
				"Account":         testAccount,
				"Destination":     testSigner,
				"Amount":          "1000000",
				"Fee":             "12",
				"Sequence":        uint32(1),
				"date":            uint32(700000000),
				"ledger_index":    uint32(12345),
				"inLedger":        uint32(12345),
				"validated":       true,
				"meta":            map[string]any{"TransactionResult": "tesSUCCESS"},
				"ctid":            "C000000100000000",
			},
			want: pinnedPaymentSigningHash,
		},
		{
			name: "fail - unknown lowercase typo is rejected",
			tx: map[string]any{
				"TransactionType": "Payment",
				"Account":         testAccount,
				"Destination":     testSigner,
				"Amount":          "1000000",
				"Fee":             "12",
				"Sequence":        uint32(1),
				"accout":          testAccount,
			},
			wantError: true,
		},
		{
			name: "fail - unknown non-lowercase field on non-Payment is rejected",
			tx: map[string]any{
				"TransactionType": "OfferCreate",
				"Account":         testAccount,
				"DeliverMax":      "15",
				"Fee":             "12",
				"Sequence":        uint32(1),
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TxSigning(tt.tx)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, got)
				return
			}
			if tt.wantError {
				require.Error(t, err)
				require.Empty(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, independentHash, got)
			require.Equal(t, tt.want, got)
		})
	}

	changedDigest, err := TxSigning(changedDeliverMaxTx)
	require.NoError(t, err)
	require.NotEqual(t, pinnedPaymentSigningHash, changedDigest)
	require.Equal(t, "1000000", deliverMaxOnlyTx["DeliverMax"])
	require.NotContains(t, deliverMaxOnlyTx, "Amount")
}

func TestSignTxDeliverMax(t *testing.T) {
	signedPayment := map[string]any{
		"TransactionType": "Payment",
		"Account":         testAccount,
		"Destination":     testSigner,
		"Amount":          "1000000",
		"Fee":             "12",
		"Sequence":        uint32(1),
		"SigningPubKey":   testPublicKey,
		"TxnSignature":    testSignature,
	}
	wantHash, err := SignTx(signedPayment)
	require.NoError(t, err)

	deliverMaxOnly := maps.Clone(signedPayment)
	delete(deliverMaxOnly, "Amount")
	deliverMaxOnly["DeliverMax"] = "1000000"

	gotHash, err := SignTx(deliverMaxOnly)
	require.NoError(t, err)
	require.Equal(t, wantHash, gotHash)
	require.Equal(t, "1000000", deliverMaxOnly["DeliverMax"])
	require.NotContains(t, deliverMaxOnly, "Amount")

	conflicting := maps.Clone(signedPayment)
	conflicting["DeliverMax"] = "2000000"
	gotHash, err = SignTx(conflicting)
	require.ErrorIs(t, err, ErrAmountAndDeliverMaxMustBeIdentical)
	require.Empty(t, gotHash)
}

func TestSignTxSignedFormMatrix(t *testing.T) {
	validSigner := map[string]any{
		"Signer": map[string]any{
			"Account":       testSigner,
			"SigningPubKey": testPublicKey,
			"TxnSignature":  testSignature,
		},
	}
	base := func() map[string]any {
		return map[string]any{
			"TransactionType": "Payment",
			"Account":         testAccount,
			"Flags":           uint32(0),
		}
	}
	with := func(fields map[string]any) map[string]any {
		tx := base()
		maps.Copy(tx, fields)
		return tx
	}

	tests := []struct {
		name        string
		tx          map[string]any
		expectedErr error
	}{
		{
			name: "pass - complete single-sign",
			tx: with(map[string]any{
				"SigningPubKey": testPublicKey,
				"TxnSignature":  testSignature,
			}),
		},
		{
			name: "pass - named transaction type",
			tx: with(map[string]any{
				"TransactionType": transaction.PaymentTx,
				"SigningPubKey":   testPublicKey,
				"TxnSignature":    testSignature,
			}),
		},
		{
			name: "pass - complete multisign",
			tx: with(map[string]any{
				"SigningPubKey": "",
				"Signers":       []any{validSigner},
			}),
		},
		{
			name:        "fail - unsigned",
			tx:          base(),
			expectedErr: ErrNonSignedTransaction,
		},
		{
			name:        "fail - single-sign missing signature",
			tx:          with(map[string]any{"SigningPubKey": testPublicKey}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name:        "fail - single-sign missing public key",
			tx:          with(map[string]any{"TxnSignature": testSignature}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name: "fail - single-sign empty field",
			tx: with(map[string]any{
				"SigningPubKey": "",
				"TxnSignature":  testSignature,
			}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name: "fail - mixed single and multisign",
			tx: with(map[string]any{
				"SigningPubKey": testPublicKey,
				"TxnSignature":  testSignature,
				"Signers":       []any{validSigner},
			}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name:        "fail - empty signers",
			tx:          with(map[string]any{"SigningPubKey": "", "Signers": []any{}}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name: "fail - signer missing account",
			tx: with(map[string]any{"Signers": []any{map[string]any{
				"Signer": map[string]any{"SigningPubKey": testPublicKey, "TxnSignature": testSignature},
			}}}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name: "fail - signer missing public key",
			tx: with(map[string]any{"Signers": []any{map[string]any{
				"Signer": map[string]any{"Account": testSigner, "TxnSignature": testSignature},
			}}}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name: "fail - signer missing signature",
			tx: with(map[string]any{"Signers": []any{map[string]any{
				"Signer": map[string]any{"Account": testSigner, "SigningPubKey": testPublicKey},
			}}}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name:        "fail - malformed signer wrapper",
			tx:          with(map[string]any{"Signers": []any{"not an object"}}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name: "pass - explicitly unsigned inner Batch",
			tx: with(map[string]any{
				"Flags":         uint32(types.TfInnerBatchTxn),
				"SigningPubKey": "",
			}),
		},
		{
			name:        "fail - inner Batch missing empty SigningPubKey",
			tx:          with(map[string]any{"Flags": uint32(types.TfInnerBatchTxn)}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name: "fail - inner Batch has signature",
			tx: with(map[string]any{
				"Flags":         uint32(types.TfInnerBatchTxn),
				"SigningPubKey": "",
				"TxnSignature":  testSignature,
			}),
			expectedErr: ErrInvalidSignedTransaction,
		},
		{
			name: "fail - inner Batch has signers",
			tx: with(map[string]any{
				"Flags":         uint32(types.TfInnerBatchTxn),
				"SigningPubKey": "",
				"Signers":       []any{},
			}),
			expectedErr: ErrInvalidSignedTransaction,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := SignTx(tt.tx)
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.Empty(t, hash)
				return
			}
			require.NoError(t, err)
			require.NotEmpty(t, hash)
		})
	}
}

func TestSignTxPseudoTransactions(t *testing.T) {
	// These vectors are validated mainnet transactions:
	// EnableAmendment: https://livenet.xrpl.org/transactions/CA4562711E4679FE9317DD767871E90A404C7A8B84FAFD35EC2CF0231F1F6DAF
	// SetFee: https://livenet.xrpl.org/transactions/1C15FEA3E1D50F96B6598607FC773FF1F6E0125F30160144BE0C5CBC52F5151B
	// UNLModify: https://livenet.xrpl.org/transactions/80CDD04AC3C26F02C678881C546280C116648C9B116F87320B1CE68490F13907
	refFeeUnits := uint32(10)
	reserveBase := uint32(20000000)
	reserveInc := uint32(5000000)
	disablingOne := uint8(1)
	tests := []struct {
		name   string
		txType transaction.TxType
		code   int32
		tx     map[string]any
		typed  interface {
			Flatten() transaction.FlatTransaction
		}
		expected string
	}{
		{
			name:   "EnableAmendment",
			txType: transaction.EnableAmendmentTx,
			code:   100,
			tx: map[string]any{
				"Account":         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
				"Amendment":       "AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E",
				"Fee":             "0",
				"LedgerSequence":  uint32(84206081),
				"Sequence":        uint32(0),
				"SigningPubKey":   "",
				"TransactionType": transaction.EnableAmendmentTx.String(),
			},
			typed: &transaction.EnableAmendment{
				BaseTx:         transaction.BaseTx{Account: "rrrrrrrrrrrrrrrrrrrrrhoLvTp", TransactionType: transaction.EnableAmendmentTx},
				Amendment:      "AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E",
				LedgerSequence: 84206081,
			},
			expected: "CA4562711E4679FE9317DD767871E90A404C7A8B84FAFD35EC2CF0231F1F6DAF",
		},
		{
			name:   "SetFee",
			txType: transaction.SetFeeTx,
			code:   101,
			tx: map[string]any{
				"Account":           "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
				"BaseFee":           "000000000000000A",
				"Fee":               "0",
				"ReferenceFeeUnits": uint32(10),
				"ReserveBase":       uint32(20000000),
				"ReserveIncrement":  uint32(5000000),
				"Sequence":          uint32(0),
				"SigningPubKey":     "",
				"TransactionType":   transaction.SetFeeTx.String(),
			},
			typed: &transaction.SetFee{
				BaseTx:            transaction.BaseTx{Account: "rrrrrrrrrrrrrrrrrrrrrhoLvTp", TransactionType: transaction.SetFeeTx},
				BaseFee:           "000000000000000A",
				ReferenceFeeUnits: &refFeeUnits,
				ReserveBase:       &reserveBase,
				ReserveIncrement:  &reserveInc,
			},
			expected: "1C15FEA3E1D50F96B6598607FC773FF1F6E0125F30160144BE0C5CBC52F5151B",
		},
		{
			name:   "UNLModify",
			txType: transaction.UNLModifyTx,
			code:   102,
			tx: map[string]any{
				"Account":            "",
				"Fee":                "0",
				"LedgerSequence":     uint32(67850752),
				"Sequence":           uint32(0),
				"SigningPubKey":      "",
				"TransactionType":    transaction.UNLModifyTx.String(),
				"UNLModifyDisabling": uint8(1),
				"UNLModifyValidator": "EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539",
			},
			typed: &transaction.UNLModify{
				BaseTx:             transaction.BaseTx{Account: "", TransactionType: transaction.UNLModifyTx},
				LedgerSequence:     67850752,
				UNLModifyDisabling: &disablingOne,
				UNLModifyValidator: "EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539",
			},
			expected: "80CDD04AC3C26F02C678881C546280C116648C9B116F87320B1CE68490F13907",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := SignTx(tt.tx)
			require.NoError(t, err)
			require.Equal(t, tt.expected, actual)

			actualTyped, err := SignTx(tt.typed.Flatten())
			require.NoError(t, err)
			require.Equal(t, tt.expected, actualTyped)

			// JSON marshaling of typed pseudo-transactions must preserve the exact transaction ID.
			marshaled, err := json.Marshal(tt.typed)
			require.NoError(t, err)
			var roundTripped map[string]any
			require.NoError(t, json.Unmarshal(marshaled, &roundTripped))
			actualRoundTrip, err := SignTx(roundTripped)
			require.NoError(t, err)
			require.Equal(t, tt.expected, actualRoundTrip)

			namedTx := maps.Clone(tt.tx)
			namedTx["TransactionType"] = tt.txType
			actual, err = SignTx(namedTx)
			require.NoError(t, err)
			require.Equal(t, tt.expected, actual)
			require.IsType(t, transaction.TxType(""), namedTx["TransactionType"])

			for _, numericType := range []any{tt.code, json.Number(strconv.Itoa(int(tt.code)))} {
				numericTx := maps.Clone(tt.tx)
				numericTx["TransactionType"] = numericType

				actual, err = SignTx(numericTx)
				require.NoError(t, err)
				require.Equal(t, tt.expected, actual)

				blob, err := binarycodec.Encode(numericTx)
				require.NoError(t, err)
				actual, err = SignTxBlob(blob)
				require.NoError(t, err)
				require.Equal(t, tt.expected, actual)
			}

			blob, err := binarycodec.Encode(tt.tx)
			require.NoError(t, err)
			actual, err = SignTxBlob(blob)
			require.NoError(t, err)
			require.Equal(t, tt.expected, actual)
		})
	}
}

func TestSignTxPseudoTransactionSigningFields(t *testing.T) {
	validSigner := map[string]any{
		"Signer": map[string]any{
			"Account":       testSigner,
			"SigningPubKey": testPublicKey,
			"TxnSignature":  testSignature,
		},
	}
	tests := []struct {
		name     string
		fields   map[string]any
		wantErr  bool
		blobPath bool
	}{
		{name: "pass - absent SigningPubKey", blobPath: true},
		{name: "pass - empty SigningPubKey", fields: map[string]any{"SigningPubKey": ""}, blobPath: true},
		{name: "fail - nonempty SigningPubKey", fields: map[string]any{"SigningPubKey": testPublicKey}, wantErr: true, blobPath: true},
		{name: "fail - false SigningPubKey", fields: map[string]any{"SigningPubKey": false}, wantErr: true},
		{name: "fail - empty TxnSignature", fields: map[string]any{"TxnSignature": ""}, wantErr: true, blobPath: true},
		{name: "fail - nonempty TxnSignature", fields: map[string]any{"TxnSignature": testSignature}, wantErr: true, blobPath: true},
		{name: "fail - false TxnSignature", fields: map[string]any{"TxnSignature": false}, wantErr: true},
		{name: "fail - empty Signers", fields: map[string]any{"Signers": []any{}}, wantErr: true, blobPath: true},
		{name: "fail - nonempty Signers", fields: map[string]any{"Signers": []any{validSigner}}, wantErr: true, blobPath: true},
		{name: "fail - false Signers", fields: map[string]any{"Signers": false}, wantErr: true},
	}

	for _, txType := range []transaction.TxType{
		transaction.EnableAmendmentTx,
		transaction.SetFeeTx,
		transaction.UNLModifyTx,
	} {
		t.Run(txType.String(), func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					tx := map[string]any{"TransactionType": txType}
					maps.Copy(tx, tt.fields)

					hash, err := SignTx(tx)
					if tt.wantErr {
						require.ErrorIs(t, err, ErrInvalidSignedTransaction)
						require.Empty(t, hash)
					} else {
						require.NoError(t, err)
						require.NotEmpty(t, hash)
					}

					if !tt.blobPath {
						return
					}
					blobTx := maps.Clone(tx)
					blobTx["TransactionType"] = txType.String()
					blob, err := binarycodec.Encode(blobTx)
					require.NoError(t, err)

					hash, err = SignTxBlob(blob)
					if tt.wantErr {
						require.ErrorIs(t, err, ErrInvalidSignedTransaction)
						require.Empty(t, hash)
					} else {
						require.NoError(t, err)
						require.NotEmpty(t, hash)
					}
				})
			}
		})
	}
}

func TestSignTxMalformedTransactionType(t *testing.T) {
	tests := []struct {
		name  string
		value any
	}{
		{name: "nil", value: nil},
		{name: "boolean", value: false},
		{name: "unknown string", value: "Unknown"},
		{name: "unknown named string", value: transaction.TxType("Unknown")},
		{name: "slice", value: []string{transaction.EnableAmendmentTx.String()}},
		{name: "map", value: map[string]string{"type": transaction.EnableAmendmentTx.String()}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NotPanics(t, func() {
				hash, err := SignTx(map[string]any{
					"TransactionType": tt.value,
					"Account":         testAccount,
					"SigningPubKey":   testPublicKey,
					"TxnSignature":    testSignature,
				})
				require.Error(t, err)
				require.Empty(t, hash)
			})
		})
	}
}

func TestSignTxBlob(t *testing.T) {
	t.Run("pass - complete single-sign blob", func(t *testing.T) {
		blob, err := binarycodec.Encode(map[string]any{
			"TransactionType": "Payment",
			"Account":         testAccount,
			"Flags":           uint32(0),
			"SigningPubKey":   testPublicKey,
			"TxnSignature":    testSignature,
		})
		require.NoError(t, err)

		hash, err := SignTxBlob(blob)
		require.NoError(t, err)
		require.NotEmpty(t, hash)
	})

	t.Run("fail - empty blob returns ErrInvalidHex", func(t *testing.T) {
		hash, err := SignTxBlob("")
		require.ErrorIs(t, err, ErrInvalidHex)
		require.Empty(t, hash)
	})

	t.Run("fail - odd-length hex returns ErrInvalidHex and hex.ErrLength", func(t *testing.T) {
		hash, err := SignTxBlob("A")
		require.ErrorIs(t, err, ErrInvalidHex)
		require.ErrorIs(t, err, hex.ErrLength)
		require.Empty(t, hash)
	})

	t.Run("fail - invalid hex character returns ErrInvalidHex and hex.InvalidByteError", func(t *testing.T) {
		hash, err := SignTxBlob("ZZ")
		require.ErrorIs(t, err, ErrInvalidHex)
		var invalidByte hex.InvalidByteError
		require.ErrorAs(t, err, &invalidByte)
		require.Empty(t, hash)
	})

	t.Run("fail - malformed blob returns error without panic", func(t *testing.T) {
		require.NotPanics(t, func() {
			hash, err := SignTxBlob("not-a-transaction-blob")
			require.ErrorIs(t, err, ErrInvalidHex)
			require.Empty(t, hash)
		})
	})

	t.Run("fail - partial signed blob", func(t *testing.T) {
		blob, err := binarycodec.Encode(map[string]any{
			"TransactionType": "Payment",
			"Account":         testAccount,
			"Flags":           uint32(0),
			"SigningPubKey":   testPublicKey,
		})
		require.NoError(t, err)

		hash, err := SignTxBlob(blob)
		require.ErrorIs(t, err, ErrInvalidSignedTransaction)
		require.Empty(t, hash)
	})
}
