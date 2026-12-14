package wallet

import (
	"maps"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type preflightSignMethod struct {
	name string
	sign func(transaction.FlatTransaction) (string, string, error)
}

type namedSigners []types.Signer

func preflightSignMethods(w *Wallet) []preflightSignMethod {
	return []preflightSignMethod{
		{name: "Sign", sign: w.Sign},
		{name: "Multisign", sign: w.Multisign},
		{name: "MultisignAs", sign: func(tx transaction.FlatTransaction) (string, string, error) {
			return w.MultisignAs(tx, w.ClassicAddress.String())
		}},
	}
}

func preflightTestWallet() *Wallet {
	return &Wallet{
		PublicKey:      "EDE5638D8055CCD45EBF7F5FFD59FC1703D6BC00800BBA19F158119DAA1A52A8D5",
		PrivateKey:     "ED0A961B472E78B89F1AE6A7CC4FB55FD083B36661D3D124E1BA29998346AE1AA1",
		ClassicAddress: "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
	}
}

func preflightBasePayment() map[string]any {
	return map[string]any{
		"Account":         "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
		"TransactionType": "Payment",
		"Destination":     "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
		"Flags":           uint32(0),
		"Fee":             "12",
		"Sequence":        uint32(1798962),
	}
}

func TestSignAndMultisignDeliverMax(t *testing.T) {
	t.Parallel()

	w := preflightTestWallet()
	iouAmount := map[string]any{
		"currency": "USD",
		"issuer":   "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
		"value":    "10",
	}

	testCases := []struct {
		name           string
		txType         any
		amount         any
		hasAmount      bool
		deliverMax     any
		expectedAmount any
		expectedErr    error
	}{
		{
			name:           "pass - Payment with DeliverMax only (XRP)",
			txType:         "Payment",
			deliverMax:     "15",
			expectedAmount: "15",
		},
		{
			name:           "pass - Payment with DeliverMax only (issued currency)",
			txType:         "Payment",
			deliverMax:     iouAmount,
			expectedAmount: iouAmount,
		},
		{
			name:           "pass - Payment with identical Amount and DeliverMax (XRP)",
			txType:         "Payment",
			amount:         "15",
			hasAmount:      true,
			deliverMax:     "15",
			expectedAmount: "15",
		},
		{
			name:           "pass - Payment with identical Amount and DeliverMax (issued currency)",
			txType:         "Payment",
			amount:         iouAmount,
			hasAmount:      true,
			deliverMax:     maps.Clone(iouAmount),
			expectedAmount: iouAmount,
		},
		{
			name:           "pass - numeric Payment (uint16 0) with DeliverMax only",
			txType:         uint16(0),
			deliverMax:     "15",
			expectedAmount: "15",
		},
		{
			name:           "pass - numeric Payment (int 0) with DeliverMax only",
			txType:         0,
			deliverMax:     "15",
			expectedAmount: "15",
		},
		{
			name:           "pass - numeric Payment (float64 0) with DeliverMax only",
			txType:         float64(0),
			deliverMax:     "15",
			expectedAmount: "15",
		},
		{
			name:        "fail - Payment with conflicting Amount and DeliverMax",
			txType:      "Payment",
			amount:      "15",
			hasAmount:   true,
			deliverMax:  "20",
			expectedErr: ErrAmountAndDeliverMaxMustBeIdentical,
		},
		{
			name:        "fail - numeric Payment (uint16 0) with conflicting Amount and DeliverMax",
			txType:      uint16(0),
			amount:      "15",
			hasAmount:   true,
			deliverMax:  "20",
			expectedErr: ErrAmountAndDeliverMaxMustBeIdentical,
		},
		{
			name:        "fail - numeric Payment (float64 0) with conflicting Amount and DeliverMax",
			txType:      float64(0),
			amount:      "15",
			hasAmount:   true,
			deliverMax:  "20",
			expectedErr: ErrAmountAndDeliverMaxMustBeIdentical,
		},
	}

	for _, method := range preflightSignMethods(w) {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()
			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					t.Parallel()
					tx := preflightBasePayment()
					tx["TransactionType"] = tc.txType
					if tc.hasAmount {
						tx["Amount"] = tc.amount
					}
					tx["DeliverMax"] = tc.deliverMax
					original := clientinternal.CloneTransaction(tx)

					blob, txHash, err := method.sign(tx)
					assert.Equal(t, original, tx, "%s must not mutate input transaction", method.name)

					if tc.expectedErr != nil {
						require.ErrorIs(t, err, tc.expectedErr)
						assert.Empty(t, blob)
						assert.Empty(t, txHash)
						return
					}

					require.NoError(t, err)
					require.NotEmpty(t, blob)
					require.NotEmpty(t, txHash)

					decoded, err := binarycodec.Decode(blob)
					require.NoError(t, err)
					assert.Equal(t, "Payment", decoded["TransactionType"])
					assert.Equal(t, tc.expectedAmount, decoded["Amount"])
					assert.NotContains(t, decoded, "DeliverMax")

					canonical := preflightBasePayment()
					canonical["Amount"] = tc.expectedAmount
					wantBlob, wantHash, err := method.sign(canonical)
					require.NoError(t, err)
					assert.Equal(t, wantBlob, blob)
					assert.Equal(t, wantHash, txHash)
				})
			}
		})
	}
}

func TestSignAndMultisignIgnoreDeliverMaxOnNonPayment(t *testing.T) {
	t.Parallel()

	w := preflightTestWallet()
	baseOfferCreate := func() map[string]any {
		return map[string]any{
			"Account":         "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
			"TransactionType": "OfferCreate",
			"TakerPays":       "1000000",
			"TakerGets": map[string]any{
				"currency": "USD",
				"issuer":   "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
				"value":    "10",
			},
			"Fee":        "12",
			"Sequence":   uint32(1798962),
			"DeliverMax": "15",
		}
	}

	for _, method := range preflightSignMethods(w) {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()
			tx := baseOfferCreate()
			original := clientinternal.CloneTransaction(tx)

			blob, txHash, err := method.sign(tx)
			require.NoError(t, err)
			require.NotEmpty(t, blob)
			require.NotEmpty(t, txHash)
			assert.Equal(t, original, tx, "%s must not mutate input transaction", method.name)

			decoded, err := binarycodec.Decode(blob)
			require.NoError(t, err)
			assert.Equal(t, "OfferCreate", decoded["TransactionType"])
			assert.NotContains(t, decoded, "Amount")
			assert.NotContains(t, decoded, "DeliverMax")
		})
	}
}

func TestSignAndMultisignIgnoreEmptyOrNilSignatureFields(t *testing.T) {
	t.Parallel()

	w := preflightTestWallet()
	baseTx := func() map[string]any {
		tx := preflightBasePayment()
		tx["Amount"] = "15"
		return tx
	}

	testCases := []struct {
		name  string
		extra map[string]any
	}{
		{
			name:  "pass - empty TxnSignature string",
			extra: map[string]any{"TxnSignature": ""},
		},
		{
			name:  "pass - nil TxnSignature",
			extra: map[string]any{"TxnSignature": nil},
		},
		{
			name:  "pass - typed nil *string TxnSignature",
			extra: map[string]any{"TxnSignature": (*string)(nil)},
		},
		{
			name:  "pass - nil Signers",
			extra: map[string]any{"Signers": nil},
		},
		{
			name:  "pass - typed nil []any Signers",
			extra: map[string]any{"Signers": ([]any)(nil)},
		},
		{
			name:  "pass - typed nil []map[string]any Signers",
			extra: map[string]any{"Signers": ([]map[string]any)(nil)},
		},
		{
			name:  "pass - typed nil []types.Signer Signers",
			extra: map[string]any{"Signers": ([]types.Signer)(nil)},
		},
		{
			name:  "pass - typed nil []*types.Signer Signers",
			extra: map[string]any{"Signers": ([]*types.Signer)(nil)},
		},
		{
			name:  "pass - typed nil namedSigners Signers",
			extra: map[string]any{"Signers": namedSigners(nil)},
		},
		{
			name:  "pass - empty TxnSignature and nil Signers with SigningPubKey",
			extra: map[string]any{"SigningPubKey": "", "TxnSignature": "", "Signers": nil},
		},
	}

	for _, method := range preflightSignMethods(w) {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()
			wantBlob, wantHash, err := method.sign(baseTx())
			require.NoError(t, err)

			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					t.Parallel()
					tx := baseTx()
					maps.Copy(tx, tc.extra)
					original := maps.Clone(tx)

					blob, txHash, err := method.sign(tx)
					require.NoError(t, err)
					assert.Equal(t, wantBlob, blob)
					assert.Equal(t, wantHash, txHash)
					assert.Equal(t, original, tx, "%s must not mutate input transaction", method.name)
				})
			}
		})
	}
}

func TestSignAndMultisignPreflightRejections(t *testing.T) {
	t.Parallel()

	w := preflightTestWallet()
	// Invalid private key ensures every case below is rejected by preflight
	// before signature computation or post-encode hashing can run.
	rejectWallet := &Wallet{
		PublicKey:      w.PublicKey,
		PrivateKey:     "not-a-valid-private-key",
		ClassicAddress: w.ClassicAddress,
	}
	baseTx := func() map[string]any {
		tx := preflightBasePayment()
		tx["Amount"] = "15"
		return tx
	}

	singleBlob, _, err := w.Sign(baseTx())
	require.NoError(t, err)
	singleSignedTx, err := binarycodec.Decode(singleBlob)
	require.NoError(t, err)

	multiBlob, _, err := w.Multisign(baseTx())
	require.NoError(t, err)
	multisignedTx, err := binarycodec.Decode(multiBlob)
	require.NoError(t, err)

	validSigners := []any{
		map[string]any{
			"Signer": map[string]any{
				"Account":       w.ClassicAddress.String(),
				"SigningPubKey": w.PublicKey,
				"TxnSignature":  "AABBCC",
			},
		},
	}

	withFields := func(extra map[string]any) map[string]any {
		tx := baseTx()
		maps.Copy(tx, extra)
		return tx
	}

	testCases := []struct {
		name           string
		tx             map[string]any
		expectedErrs   []error
		unexpectedErrs []error
	}{
		{
			name:           "fail - already single-signed transaction",
			tx:             clientinternal.CloneTransaction(singleSignedTx),
			expectedErrs:   []error{ErrTransactionAlreadySigned},
			unexpectedErrs: []error{ErrInvalidSignedTransaction},
		},
		{
			name:           "fail - already multisigned transaction",
			tx:             clientinternal.CloneTransaction(multisignedTx),
			expectedErrs:   []error{ErrTransactionAlreadySigned},
			unexpectedErrs: []error{ErrInvalidSignedTransaction},
		},
		{
			name:           "fail - TxnSignature set without SigningPubKey",
			tx:             withFields(map[string]any{"TxnSignature": "AABBCC"}),
			expectedErrs:   []error{ErrTransactionAlreadySigned},
			unexpectedErrs: []error{ErrInvalidSignedTransaction},
		},
		{
			name:           "fail - Signers set without SigningPubKey",
			tx:             withFields(map[string]any{"Signers": validSigners}),
			expectedErrs:   []error{ErrTransactionAlreadySigned},
			unexpectedErrs: []error{ErrInvalidSignedTransaction},
		},
		{
			name:           "fail - mixed TxnSignature and Signers",
			tx:             withFields(map[string]any{"SigningPubKey": w.PublicKey, "TxnSignature": "AABBCC", "Signers": validSigners}),
			expectedErrs:   []error{ErrTransactionAlreadySigned},
			unexpectedErrs: []error{ErrInvalidSignedTransaction},
		},
		{
			name:           "fail - non-string TxnSignature",
			tx:             withFields(map[string]any{"TxnSignature": 42}),
			expectedErrs:   []error{ErrTransactionAlreadySigned},
			unexpectedErrs: []error{ErrInvalidSignedTransaction},
		},
		{
			name:           "fail - empty Signers []any slice",
			tx:             withFields(map[string]any{"SigningPubKey": "", "Signers": []any{}}),
			expectedErrs:   []error{ErrTransactionAlreadySigned},
			unexpectedErrs: []error{ErrInvalidSignedTransaction},
		},
		{
			name:           "fail - empty Signers []map[string]any slice",
			tx:             withFields(map[string]any{"SigningPubKey": "", "Signers": []map[string]any{}}),
			expectedErrs:   []error{ErrTransactionAlreadySigned},
			unexpectedErrs: []error{ErrInvalidSignedTransaction},
		},
		{
			name:           "fail - empty Signers namedSigners slice",
			tx:             withFields(map[string]any{"SigningPubKey": "", "Signers": namedSigners{}}),
			expectedErrs:   []error{ErrTransactionAlreadySigned},
			unexpectedErrs: []error{ErrInvalidSignedTransaction},
		},
		{
			name:           "fail - standalone TfInnerBatchTxn as uint32",
			tx:             withFields(map[string]any{"Flags": uint32(types.TfInnerBatchTxn)}),
			expectedErrs:   []error{ErrInvalidSignedTransaction},
			unexpectedErrs: []error{ErrTransactionAlreadySigned},
		},
		{
			name:           "fail - standalone TfInnerBatchTxn as JSON float64",
			tx:             withFields(map[string]any{"Flags": float64(types.TfInnerBatchTxn)}),
			expectedErrs:   []error{ErrInvalidSignedTransaction},
			unexpectedErrs: []error{ErrTransactionAlreadySigned},
		},
		{
			name:           "fail - standalone TfInnerBatchTxn combined with other flags",
			tx:             withFields(map[string]any{"Flags": uint32(types.TfInnerBatchTxn | transaction.TfPartialPayment)}),
			expectedErrs:   []error{ErrInvalidSignedTransaction},
			unexpectedErrs: []error{ErrTransactionAlreadySigned},
		},
		{
			name:           "fail - standalone TfInnerBatchTxn with empty SigningPubKey",
			tx:             withFields(map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "SigningPubKey": ""}),
			expectedErrs:   []error{ErrInvalidSignedTransaction},
			unexpectedErrs: []error{ErrTransactionAlreadySigned},
		},
		{
			name:           "fail - standalone TfInnerBatchTxn with TxnSignature",
			tx:             withFields(map[string]any{"Flags": uint32(types.TfInnerBatchTxn), "TxnSignature": "AABBCC"}),
			expectedErrs:   []error{ErrInvalidSignedTransaction},
			unexpectedErrs: []error{ErrTransactionAlreadySigned},
		},
	}

	for _, method := range preflightSignMethods(rejectWallet) {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()
			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					t.Parallel()
					tx := clientinternal.CloneTransaction(tc.tx)
					original := clientinternal.CloneTransaction(tx)

					blob, txHash, err := method.sign(tx)
					require.Error(t, err)
					for _, expected := range tc.expectedErrs {
						require.ErrorIs(t, err, expected)
					}
					for _, unexpected := range tc.unexpectedErrs {
						require.NotErrorIs(t, err, unexpected)
					}
					assert.NotContains(t, err.Error(), "submitted", "%s offline preflight error must not reference submission", method.name)
					assert.Empty(t, blob)
					assert.Empty(t, txHash)
					assert.Equal(t, original, tx, "%s must not mutate input transaction on error", method.name)
				})
			}
		})
	}
}

func TestSignAndMultisignAllowOuterBatch(t *testing.T) {
	t.Parallel()

	submitter, err := FromSeed("sEd7HmQFsoyj5TAm6d98gytM9LJA1MF", "")
	require.NoError(t, err)
	innerSigner, err := FromSeed("sEdTCFHBquP36KursdZ17ZiuZenJZHg", "")
	require.NoError(t, err)

	outerBatch := transaction.FlatTransaction{
		"Account":         submitter.ClassicAddress.String(),
		"TransactionType": "Batch",
		"Sequence":        uint32(5),
		"Fee":             "40",
		"Flags":           uint32(transaction.TfAllOrNothing),
		"RawTransactions": []map[string]any{
			{
				"RawTransaction": map[string]any{
					"Account":         innerSigner.ClassicAddress.String(),
					"TransactionType": "Payment",
					"Sequence":        uint32(215),
					"Flags":           uint32(types.TfInnerBatchTxn),
					"Fee":             "0",
					"SigningPubKey":   "",
					"Destination":     submitter.ClassicAddress.String(),
					"Amount":          "1",
				},
			},
			{
				"RawTransaction": map[string]any{
					"Account":         submitter.ClassicAddress.String(),
					"TransactionType": "Payment",
					"Sequence":        uint32(6),
					"Flags":           uint32(types.TfInnerBatchTxn),
					"Fee":             "0",
					"SigningPubKey":   "",
					"Destination":     innerSigner.ClassicAddress.String(),
					"Amount":          "1",
				},
			},
		},
	}
	require.NoError(t, SignMultiBatch(innerSigner, &outerBatch, nil))

	for _, method := range preflightSignMethods(&submitter) {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()
			tx := clientinternal.CloneTransaction(outerBatch)
			blob, txHash, err := method.sign(tx)
			require.NoError(t, err)
			assert.NotEmpty(t, blob)
			assert.NotEmpty(t, txHash)

			decoded, err := binarycodec.Decode(blob)
			require.NoError(t, err)
			assert.Equal(t, "Batch", decoded["TransactionType"])
			batchSigners, ok := decoded["BatchSigners"].([]any)
			require.True(t, ok, "BatchSigners must survive signing")
			require.Len(t, batchSigners, 1)
			rawTransactions, ok := decoded["RawTransactions"].([]any)
			require.True(t, ok, "RawTransactions must survive signing")
			require.Len(t, rawTransactions, 2)
		})
	}
}
