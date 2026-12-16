// Package clienttest provides shared transport-agnostic test harnesses for xrpl/rpc and xrpl/websocket.
package clienttest

import (
	"encoding/json"
	"maps"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	binarycodectypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	transactiontypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/stretchr/testify/require"
)

// PseudoTxHarness abstracts the submission and autofill methods tested across RPC and WebSocket clients.
type PseudoTxHarness struct {
	SubmitTx            func(tx transaction.FlatTransaction, w *wallet.Wallet) error
	SubmitTxAndWait     func(tx transaction.FlatTransaction, w *wallet.Wallet) error
	SubmitTxBlob        func(blob string) error
	SubmitTxBlobAndWait func(blob string) error
	SubmitMultisigned   func(blob string) error
	Autofill            func(tx *transaction.FlatTransaction) error
	AutofillMultisigned func(tx *transaction.FlatTransaction, nSigners uint64) error
	RequestCount        func() int
}

// RunPseudoTransactionRejectionTests verifies that a client rejects consensus-generated
// pseudo-transactions (including numeric codes, Batch inners, nested Batches, and signed blobs)
// locally before issuing any network requests, both with cached and uncached network identity.
func RunPseudoTransactionRejectionTests(
	t *testing.T,
	newWarmHarness func(t *testing.T) PseudoTxHarness,
	newColdHarness func(t *testing.T) PseudoTxHarness,
) {
	t.Helper()

	signer, err := wallet.FromSeed("sEdSuqBPSQaood2DmNYVkwWTn1oQTj2", "")
	require.NoError(t, err)

	baseFeeDrops := transactiontypes.XRPCurrencyAmount(10)
	reserveBaseDrops := transactiontypes.XRPCurrencyAmount(10000000)
	reserveIncDrops := transactiontypes.XRPCurrencyAmount(2000000)

	pseudoTxs := []struct {
		name string
		tx   transaction.FlatTransaction
	}{
		{
			name: "EnableAmendment",
			tx: (&transaction.EnableAmendment{
				BaseTx:         transaction.BaseTx{Account: "rrrrrrrrrrrrrrrrrrrrrhoLvTp", TransactionType: transaction.EnableAmendmentTx},
				Amendment:      "AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E",
				LedgerSequence: 84206081,
			}).Flatten(),
		},
		{
			name: "SetFee",
			tx: (&transaction.SetFee{
				BaseTx:                transaction.BaseTx{Account: "rrrrrrrrrrrrrrrrrrrrrhoLvTp", TransactionType: transaction.SetFeeTx},
				LedgerSequence:        new(uint32(86000000)),
				BaseFeeDrops:          &baseFeeDrops,
				ReserveBaseDrops:      &reserveBaseDrops,
				ReserveIncrementDrops: &reserveIncDrops,
			}).Flatten(),
		},
		{
			name: "UNLModify",
			tx: (&transaction.UNLModify{
				BaseTx:             transaction.BaseTx{Account: "", TransactionType: transaction.UNLModifyTx},
				LedgerSequence:     67850752,
				UNLModifyDisabling: new(uint8(1)),
				UNLModifyValidator: "EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539",
			}).Flatten(),
		},
	}

	for _, tc := range pseudoTxs {
		t.Run(tc.name, func(t *testing.T) {
			blob, err := binarycodec.Encode(tc.tx)
			require.NoError(t, err)
			// Decoding historical pseudo-transactions must remain unaffected.
			decoded, err := binarycodec.Decode(blob)
			require.NoError(t, err)
			require.Equal(t, tc.name, decoded["TransactionType"])

			h := newWarmHarness(t)

			require.ErrorIs(t, h.SubmitTx(tc.tx, &signer), clientinternal.ErrPseudoTransactionNotSubmittable)
			require.ErrorIs(t, h.SubmitTxAndWait(tc.tx, &signer), clientinternal.ErrPseudoTransactionNotSubmittable)
			require.ErrorIs(t, h.SubmitTxBlob(blob), clientinternal.ErrPseudoTransactionNotSubmittable)
			require.ErrorIs(t, h.SubmitTxBlobAndWait(blob), clientinternal.ErrPseudoTransactionNotSubmittable)
			require.ErrorIs(t, h.SubmitMultisigned(blob), clientinternal.ErrPseudoTransactionNotSubmittable)

			autofillTx := maps.Clone(tc.tx)
			require.ErrorIs(t, h.Autofill(&autofillTx), clientinternal.ErrPseudoTransactionNotSubmittable)
			require.Equal(t, tc.tx, autofillTx)

			require.ErrorIs(t, h.AutofillMultisigned(&autofillTx, 2), clientinternal.ErrPseudoTransactionNotSubmittable)
			require.Equal(t, tc.tx, autofillTx)

			require.Zero(t, h.RequestCount(), "pseudo-transaction submission must fail locally before any network call")
		})
	}

	t.Run("numeric pseudo-transaction types and Batch inners rejected before autofill", func(t *testing.T) {
		h := newWarmHarness(t)
		numericCases := []transaction.FlatTransaction{
			{"TransactionType": 100, "Account": "rrrrrrrrrrrrrrrrrrrrrhoLvTp"},
			{"TransactionType": uint16(101), "Account": "rrrrrrrrrrrrrrrrrrrrrhoLvTp"},
			{"TransactionType": float64(102), "Account": ""},
			{"TransactionType": json.Number("100"), "Account": "rrrrrrrrrrrrrrrrrrrrrhoLvTp"},
			{
				"TransactionType": "Batch",
				"Account":         signer.ClassicAddress.String(),
				"RawTransactions": []map[string]any{
					{"RawTransaction": map[string]any{"TransactionType": 100, "Account": "rrrrrrrrrrrrrrrrrrrrrhoLvTp", "Flags": uint32(0x40000000)}},
					{"RawTransaction": map[string]any{"TransactionType": "Payment", "Account": signer.ClassicAddress.String(), "Flags": uint32(0x40000000)}},
				},
			},
			{
				"TransactionType": "Batch",
				"Account":         signer.ClassicAddress.String(),
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Batch",
							"Account":         signer.ClassicAddress.String(),
							"RawTransactions": []map[string]any{
								{"RawTransaction": map[string]any{"TransactionType": "EnableAmendment"}},
							},
						},
					},
					{"RawTransaction": map[string]any{"TransactionType": "Payment", "Account": signer.ClassicAddress.String(), "Flags": uint32(0x40000000)}},
				},
			},
		}
		for _, tx := range numericCases {
			require.ErrorIs(t, h.SubmitTx(tx, &signer), clientinternal.ErrPseudoTransactionNotSubmittable)

			autofillTx := maps.Clone(tx)
			require.ErrorIs(t, h.Autofill(&autofillTx), clientinternal.ErrPseudoTransactionNotSubmittable)
			require.ErrorIs(t, h.AutofillMultisigned(&autofillTx, 2), clientinternal.ErrPseudoTransactionNotSubmittable)
		}
		require.Zero(t, h.RequestCount())
	})

	t.Run("cold client with uncached identity rejects Batch pseudo-tx and malformed wrappers with zero network I/O", func(t *testing.T) {
		h := newColdHarness(t)

		deepBatch := transaction.FlatTransaction{"TransactionType": "SetFee"}
		for range 11 {
			deepBatch = transaction.FlatTransaction{
				"TransactionType": "Batch",
				"Account":         signer.ClassicAddress.String(),
				"RawTransactions": []map[string]any{
					{"RawTransaction": map[string]any(deepBatch)},
				},
			}
		}

		cases := []struct {
			name    string
			tx      transaction.FlatTransaction
			wantErr error
		}{
			{
				name: "pseudo-tx first, malformed wrapper second",
				tx: transaction.FlatTransaction{
					"TransactionType": "Batch",
					"Account":         signer.ClassicAddress.String(),
					"RawTransactions": []map[string]any{
						{"RawTransaction": map[string]any{"TransactionType": "SetFee"}},
						{"RawTransaction": nil},
					},
				},
				wantErr: clientinternal.ErrPseudoTransactionNotSubmittable,
			},
			{
				name: "malformed wrapper first, pseudo-tx second",
				tx: transaction.FlatTransaction{
					"TransactionType": "Batch",
					"Account":         signer.ClassicAddress.String(),
					"RawTransactions": []map[string]any{
						{"RawTransaction": nil},
						{"RawTransaction": map[string]any{"TransactionType": "SetFee"}},
					},
				},
				wantErr: clientinternal.ErrRawTransactionFieldIsNotAnObject,
			},
			{
				name:    "excessively nested Batch rejected locally before discovery",
				tx:      deepBatch,
				wantErr: binarycodectypes.ErrMaxNestingDepth,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				autofillTx := maps.Clone(tc.tx)
				err := h.Autofill(&autofillTx)
				require.ErrorIs(t, err, tc.wantErr)
				require.Contains(t, err.Error(), "RawTransactions[0]")
			})
		}
		require.Zero(t, h.RequestCount(), "cold client must not issue server_info or any network call before rejecting Batch wrappers")
	})

	t.Run("signed, multisigned, and Batch blobs carrying pseudo-transactions rejected locally", func(t *testing.T) {
		h := newWarmHarness(t)

		signedPseudo := maps.Clone(pseudoTxs[0].tx)
		signedPseudo["LastLedgerSequence"] = uint32(90000000)
		signedPseudo["SigningPubKey"] = signer.PublicKey
		signedPseudo["TxnSignature"] = "AABBCCDD"
		signedPseudoBlob, err := binarycodec.Encode(signedPseudo)
		require.NoError(t, err)

		multisignedPseudo := maps.Clone(pseudoTxs[0].tx)
		multisignedPseudo["LastLedgerSequence"] = uint32(90000000)
		multisignedPseudo["SigningPubKey"] = ""
		multisignedPseudo["Signers"] = []any{
			map[string]any{
				"Signer": map[string]any{
					"Account":       signer.ClassicAddress.String(),
					"SigningPubKey": signer.PublicKey,
					"TxnSignature":  "AABBCCDD",
				},
			},
		}
		multisignedPseudoBlob, err := binarycodec.Encode(multisignedPseudo)
		require.NoError(t, err)

		batchWithPseudo := map[string]any{
			"TransactionType":    "Batch",
			"Account":            signer.ClassicAddress.String(),
			"Fee":                "30",
			"Flags":              uint32(0x00010000),
			"Sequence":           uint32(1),
			"LastLedgerSequence": uint32(90000000),
			"SigningPubKey":      signer.PublicKey,
			"TxnSignature":       "AABBCCDD",
			"RawTransactions": []any{
				map[string]any{
					"RawTransaction": map[string]any{
						"TransactionType": "EnableAmendment",
						"Account":         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
						"Amendment":       "AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E",
						"LedgerSequence":  uint32(84206081),
						"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
						"Fee":             "0",
						"Sequence":        uint32(0),
						"SigningPubKey":   "",
					},
				},
				map[string]any{
					"RawTransaction": map[string]any{
						"TransactionType": "Payment",
						"Account":         signer.ClassicAddress.String(),
						"Destination":     "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
						"Amount":          "1000000",
						"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
						"Fee":             "0",
						"Sequence":        uint32(2),
						"SigningPubKey":   "",
					},
				},
			},
		}
		batchBlob, err := binarycodec.Encode(batchWithPseudo)
		require.NoError(t, err)

		for _, blob := range []string{signedPseudoBlob, multisignedPseudoBlob, batchBlob} {
			require.ErrorIs(t, h.SubmitTxBlob(blob), clientinternal.ErrPseudoTransactionNotSubmittable)
			require.ErrorIs(t, h.SubmitTxBlobAndWait(blob), clientinternal.ErrPseudoTransactionNotSubmittable)
			require.ErrorIs(t, h.SubmitMultisigned(blob), clientinternal.ErrPseudoTransactionNotSubmittable)
		}
		require.Zero(t, h.RequestCount())
	})
}
