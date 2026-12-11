package wallet

import (
	"maps"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSign(t *testing.T) {
	testCases := []struct {
		name           string
		wallet         *Wallet
		tx             map[string]any
		expectedTxBlob string
		expectedHash   string
	}{
		{
			name: "Test Sign with Wallet 1",
			wallet: &Wallet{
				PublicKey:      "EDE5638D8055CCD45EBF7F5FFD59FC1703D6BC00800BBA19F158119DAA1A52A8D5",
				PrivateKey:     "ED0A961B472E78B89F1AE6A7CC4FB55FD083B36661D3D124E1BA29998346AE1AA1",
				ClassicAddress: "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
			},
			tx: map[string]any{
				"Account":         "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
				"TransactionType": "Payment",
				"Amount":          "15",
				"Destination":     "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
				"Flags":           uint32(0),
				"Fee":             "12",
				"Sequence":        uint32(1798962),
				"SigningPubKey":   "028E831F16FD85ABEDA7577B6F4F26500FAB80AEA54B8A89EEC6FA44BCC7AF5678",
			},
			expectedTxBlob: "120000220000000024001B733261400000000000000F68400000000000000C7321EDE5638D8055CCD45EBF7F5FFD59FC1703D6BC00800BBA19F158119DAA1A52A8D57440A973391D589C1D81E55516420A8D095DD98D2FC1F85E53C427EEEC22C6D3DEBADFA184005F5539E6A672CC4FA468125981584DDCE9365A6C7076F2E9CAF86B0E81143A18A088CF12B2D3E51F47A75D2A9859EF61ECA78314858233827B488ECB8D0EB940E7AC85CE41E343CF",
			expectedHash:   "37186C50D0A3FAB1218B5F7DAA235E4592F5080AF1C81F9B2678D4751C103CDF",
		},
		{
			name: "Test Sign with Wallet 2",
			wallet: &Wallet{
				PublicKey:      "ED839AE597DD34FDD0A806CE7690A7F0A753CAEEAC7A0B1DE1EF6EC647DD3CBC6D",
				PrivateKey:     "ED3841062F784C9F890249D736A0A36424497B0C53679A346B88A147F09B30CB9F",
				ClassicAddress: "rLY96NyP8Wq5yX5NQ3XdeZdUyUFBRbWNgd",
			},
			tx: map[string]any{
				"Account":         "rLY96NyP8Wq5yX5NQ3XdeZdUyUFBRbWNgd",
				"TransactionType": "Payment",
				"Amount":          "15",
				"Destination":     "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
				"Flags":           uint32(0),
				"Fee":             "12",
				"Sequence":        uint32(1798962),
				"SigningPubKey":   "028E831F16FD85ABEDA7577B6F4F26500FAB80AEA54B8A89EEC6FA44BCC7AF5678",
			},
			expectedTxBlob: "120000220000000024001B733261400000000000000F68400000000000000C7321ED839AE597DD34FDD0A806CE7690A7F0A753CAEEAC7A0B1DE1EF6EC647DD3CBC6D7440BAD74EEF422A1F8DDB28E005ECC3A19E5678EA36349722E1B8F7B76528A81D22E1CB0F0C15593613A3970B1D95CBB901C7C0F701381AD70C50FA8411778254078114D64E8ABC22DA5D143D60AEA083E17D3508DEE19C8314858233827B488ECB8D0EB940E7AC85CE41E343CF",
			expectedHash:   "94DB52A478D965C73A17427593004FD14FF74853DD667D8F3E8BF2A1FE66A11F",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			original := maps.Clone(tc.tx)

			txBlob, hash, err := tc.wallet.Sign(tc.tx)
			require.NoError(t, err)

			assert.Equal(t, tc.expectedTxBlob, txBlob)
			assert.Equal(t, tc.expectedHash, hash)
			assert.Equal(t, original, tc.tx, "Sign must not mutate the input transaction map")
			assert.NotContains(t, tc.tx, "TxnSignature", "Sign must not add TxnSignature to the input map")
		})
	}
}

func TestSignRejectsNilTransaction(t *testing.T) {
	wallet := &Wallet{}

	blob, hash, err := wallet.Sign(nil)

	require.ErrorIs(t, err, ErrNilTransaction)
	assert.Empty(t, blob)
	assert.Empty(t, hash)
}

func TestMultisignDoesNotMutateInput(t *testing.T) {
	wallet := &Wallet{
		PublicKey:      "EDE5638D8055CCD45EBF7F5FFD59FC1703D6BC00800BBA19F158119DAA1A52A8D5",
		PrivateKey:     "ED0A961B472E78B89F1AE6A7CC4FB55FD083B36661D3D124E1BA29998346AE1AA1",
		ClassicAddress: "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
	}
	tx := map[string]any{
		"Account":         "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
		"TransactionType": "Payment",
		"Amount":          "15",
		"Destination":     "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
		"Flags":           uint32(0),
		"Fee":             "12",
		"Sequence":        uint32(1798962),
		"SigningPubKey":   "028E831F16FD85ABEDA7577B6F4F26500FAB80AEA54B8A89EEC6FA44BCC7AF5678",
	}
	original := maps.Clone(tx)

	const expectedBlob = "120000220000000024001B733261400000000000000F68400000000000000C730081143A18A088CF12B2D3E51F47A75D2A9859EF61ECA78314858233827B488ECB8D0EB940E7AC85CE41E343CFF3E0107321EDE5638D8055CCD45EBF7F5FFD59FC1703D6BC00800BBA19F158119DAA1A52A8D57440F5F19EE8DEDC11F40DE59A9F18F6EF4FED39AD222A4A65271FDC2F9A7CFF70D185EA5F49536EDA24EE4D9B73FC376AFD01758C9F7CEB54F6EADC7E10DD23C60C81143A18A088CF12B2D3E51F47A75D2A9859EF61ECA7E1F1"
	const expectedHash = "6AC79CD0EF2855667E8C77445CCA052515AC7F570E0CC20C142A4131D7BC1852"

	blob, hash, err := wallet.Multisign(tx)
	require.NoError(t, err)
	assert.Equal(t, expectedBlob, blob)
	assert.Equal(t, expectedHash, hash)

	assert.Equal(t, original, tx, "Multisign must not mutate the input transaction map")
	assert.NotContains(t, tx, "Signers", "Multisign must not add Signers to the input map")
	assert.Equal(t, "028E831F16FD85ABEDA7577B6F4F26500FAB80AEA54B8A89EEC6FA44BCC7AF5678", tx["SigningPubKey"], "Multisign must not overwrite SigningPubKey on the input map")
}

func TestMultisignRejectsNilTransaction(t *testing.T) {
	wallet := &Wallet{}

	blob, hash, err := wallet.Multisign(nil)

	require.ErrorIs(t, err, ErrNilTransaction)
	assert.Empty(t, blob)
	assert.Empty(t, hash)
}

func TestMultisignAsRejectsNilTransaction(t *testing.T) {
	wallet := &Wallet{}

	blob, hash, err := wallet.MultisignAs(nil, "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59")

	require.ErrorIs(t, err, ErrNilTransaction)
	assert.Empty(t, blob)
	assert.Empty(t, hash)
}

// TestSignAndMultisignPreserveNestedSliceIdentity pins the shallow-copy contract:
// nested slices in the input transaction are not deep-cloned, and after Sign,
// Multisign, or MultisignAs the input map's nested values still reference the
// same underlying arrays as before the call.
func TestSignAndMultisignPreserveNestedSliceIdentity(t *testing.T) {
	w := &Wallet{
		PublicKey:      "EDE5638D8055CCD45EBF7F5FFD59FC1703D6BC00800BBA19F158119DAA1A52A8D5",
		PrivateKey:     "ED0A961B472E78B89F1AE6A7CC4FB55FD083B36661D3D124E1BA29998346AE1AA1",
		ClassicAddress: "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
	}
	buildTx := func() (map[string]any, []any) {
		memos := []any{
			map[string]any{
				"Memo": map[string]any{
					"MemoType": "657363726F77",
					"MemoData": "457363726F77206372656174656420666F72207061796D656E74",
				},
			},
		}
		return map[string]any{
			"Account":         "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
			"TransactionType": "Payment",
			"Amount":          "15",
			"Destination":     "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
			"Flags":           uint32(0),
			"Fee":             "12",
			"Sequence":        uint32(1798962),
			"SigningPubKey":   "028E831F16FD85ABEDA7577B6F4F26500FAB80AEA54B8A89EEC6FA44BCC7AF5678",
			"Memos":           memos,
		}, memos
	}

	for _, method := range []struct {
		name string
		sign func(transaction.FlatTransaction) (string, string, error)
	}{
		{name: "Sign", sign: w.Sign},
		{name: "Multisign", sign: w.Multisign},
		{name: "MultisignAs", sign: func(tx transaction.FlatTransaction) (string, string, error) {
			return w.MultisignAs(tx, w.ClassicAddress.String())
		}},
	} {
		t.Run(method.name, func(t *testing.T) {
			tx, memosBefore := buildTx()
			contentsBefore := []any{maps.Clone(memosBefore[0].(map[string]any))}

			_, _, err := method.sign(tx)
			require.NoError(t, err)

			memosAfter, ok := tx["Memos"].([]any)
			require.True(t, ok, "Memos must still be []any in the input map")
			assert.Same(t, &memosBefore[0], &memosAfter[0], "%s must preserve nested slice identity (shallow copy)", method.name)
			assert.Equal(t, contentsBefore, memosAfter, "%s must not mutate nested slice contents", method.name)
		})
	}
}

func TestSignAndMultisignDeliverMax(t *testing.T) {
	w := &Wallet{
		PublicKey:      "EDE5638D8055CCD45EBF7F5FFD59FC1703D6BC00800BBA19F158119DAA1A52A8D5",
		PrivateKey:     "ED0A961B472E78B89F1AE6A7CC4FB55FD083B36661D3D124E1BA29998346AE1AA1",
		ClassicAddress: "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
	}
	iouAmount := map[string]any{
		"currency": "USD",
		"issuer":   "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
		"value":    "10",
	}
	basePayment := func() map[string]any {
		return map[string]any{
			"Account":         "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
			"TransactionType": "Payment",
			"Destination":     "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
			"Flags":           uint32(0),
			"Fee":             "12",
			"Sequence":        uint32(1798962),
		}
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

	methods := []struct {
		name string
		sign func(transaction.FlatTransaction) (string, string, error)
	}{
		{name: "Sign", sign: w.Sign},
		{name: "Multisign", sign: w.Multisign},
		{name: "MultisignAs", sign: func(tx transaction.FlatTransaction) (string, string, error) {
			return w.MultisignAs(tx, w.ClassicAddress.String())
		}},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					tx := basePayment()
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

					canonical := basePayment()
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
	w := &Wallet{
		PublicKey:      "EDE5638D8055CCD45EBF7F5FFD59FC1703D6BC00800BBA19F158119DAA1A52A8D5",
		PrivateKey:     "ED0A961B472E78B89F1AE6A7CC4FB55FD083B36661D3D124E1BA29998346AE1AA1",
		ClassicAddress: "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
	}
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

	for _, method := range []struct {
		name string
		sign func(transaction.FlatTransaction) (string, string, error)
	}{
		{name: "Sign", sign: w.Sign},
		{name: "Multisign", sign: w.Multisign},
		{name: "MultisignAs", sign: func(tx transaction.FlatTransaction) (string, string, error) {
			return w.MultisignAs(tx, w.ClassicAddress.String())
		}},
	} {
		t.Run(method.name, func(t *testing.T) {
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
	w := &Wallet{
		PublicKey:      "EDE5638D8055CCD45EBF7F5FFD59FC1703D6BC00800BBA19F158119DAA1A52A8D5",
		PrivateKey:     "ED0A961B472E78B89F1AE6A7CC4FB55FD083B36661D3D124E1BA29998346AE1AA1",
		ClassicAddress: "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
	}
	baseTx := func() map[string]any {
		return map[string]any{
			"Account":         "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
			"TransactionType": "Payment",
			"Amount":          "15",
			"Destination":     "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
			"Flags":           uint32(0),
			"Fee":             "12",
			"Sequence":        uint32(1798962),
		}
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
			name:  "pass - nil Signers",
			extra: map[string]any{"Signers": nil},
		},
		{
			name:  "pass - empty TxnSignature and nil Signers with SigningPubKey",
			extra: map[string]any{"SigningPubKey": "", "TxnSignature": "", "Signers": nil},
		},
	}

	for _, method := range []struct {
		name string
		sign func(transaction.FlatTransaction) (string, string, error)
	}{
		{name: "Sign", sign: w.Sign},
		{name: "Multisign", sign: w.Multisign},
		{name: "MultisignAs", sign: func(tx transaction.FlatTransaction) (string, string, error) {
			return w.MultisignAs(tx, w.ClassicAddress.String())
		}},
	} {
		t.Run(method.name, func(t *testing.T) {
			wantBlob, wantHash, err := method.sign(baseTx())
			require.NoError(t, err)

			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					tx := baseTx()
					maps.Copy(tx, tc.extra)
					original := clientinternal.CloneTransaction(tx)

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
	w := &Wallet{
		PublicKey:      "EDE5638D8055CCD45EBF7F5FFD59FC1703D6BC00800BBA19F158119DAA1A52A8D5",
		PrivateKey:     "ED0A961B472E78B89F1AE6A7CC4FB55FD083B36661D3D124E1BA29998346AE1AA1",
		ClassicAddress: "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
	}
	// Invalid private key ensures every case below is rejected by preflight
	// before signature computation or post-encode hashing can run.
	rejectWallet := &Wallet{
		PublicKey:      w.PublicKey,
		PrivateKey:     "not-a-valid-private-key",
		ClassicAddress: w.ClassicAddress,
	}
	baseTx := func() map[string]any {
		return map[string]any{
			"Account":         "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5",
			"TransactionType": "Payment",
			"Amount":          "15",
			"Destination":     "rDwvihpE48E48F8rvNrqTb2UGWv62xqYTg",
			"Flags":           uint32(0),
			"Fee":             "12",
			"Sequence":        uint32(1798962),
		}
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
			expectedErrs:   []error{ErrTransactionAlreadySigned, ErrInvalidSignedTransaction},
			unexpectedErrs: []error{ErrMissingSigningPubKey, ErrMissingTxnSignature},
		},
		{
			name:         "fail - Signers set without SigningPubKey",
			tx:           withFields(map[string]any{"Signers": validSigners}),
			expectedErrs: []error{ErrTransactionAlreadySigned, ErrInvalidSignedTransaction},
		},
		{
			name:         "fail - mixed TxnSignature and Signers",
			tx:           withFields(map[string]any{"SigningPubKey": w.PublicKey, "TxnSignature": "AABBCC", "Signers": validSigners}),
			expectedErrs: []error{ErrTransactionAlreadySigned, ErrInvalidSignedTransaction},
		},
		{
			name:           "fail - non-string TxnSignature",
			tx:             withFields(map[string]any{"TxnSignature": 42}),
			expectedErrs:   []error{ErrTransactionAlreadySigned, ErrInvalidSignedTransaction},
			unexpectedErrs: []error{ErrMissingTxnSignature, ErrMissingSigningPubKey},
		},
		{
			name:         "fail - empty Signers slice",
			tx:           withFields(map[string]any{"SigningPubKey": "", "Signers": []any{}}),
			expectedErrs: []error{ErrTransactionAlreadySigned, ErrInvalidSignedTransaction},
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
	}

	methods := []struct {
		name string
		sign func(transaction.FlatTransaction) (string, string, error)
	}{
		{name: "Sign", sign: rejectWallet.Sign},
		{name: "Multisign", sign: rejectWallet.Multisign},
		{name: "MultisignAs", sign: func(tx transaction.FlatTransaction) (string, string, error) {
			return rejectWallet.MultisignAs(tx, rejectWallet.ClassicAddress.String())
		}},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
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
					assert.Empty(t, blob)
					assert.Empty(t, txHash)
					assert.Equal(t, original, tx, "%s must not mutate input transaction on error", method.name)
				})
			}
		})
	}
}

func TestSignAndMultisignAllowOuterBatch(t *testing.T) {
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

	for _, method := range []struct {
		name string
		sign func(transaction.FlatTransaction) (string, string, error)
	}{
		{name: "Sign", sign: submitter.Sign},
		{name: "Multisign", sign: submitter.Multisign},
		{name: "MultisignAs", sign: func(tx transaction.FlatTransaction) (string, string, error) {
			return submitter.MultisignAs(tx, submitter.ClassicAddress.String())
		}},
	} {
		t.Run(method.name, func(t *testing.T) {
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

func TestMultisignAs(t *testing.T) {
	// Pinned vector from xrpl.js Wallet signAs tests (fixtures/requests/signAs.json).
	secpWallet, err := FromSeed("ss1x3KLrSvfg7irFc1D929WXZ7z9H", "")
	require.NoError(t, err)
	edRegularKey, err := FromSeed("sEd7io6yt5dFJrcePgRiFVHvmkJhJD1", "")
	require.NoError(t, err)
	secpRegularKey, err := FromSeed("sh8i92YRnEjJy3fpFkL8txQSCVo79", "")
	require.NoError(t, err)

	const (
		expectedSignAsBlob = "120000240000000261400000003B9ACA00684000000000000032730081142E244E6F20104E57C0C60BD823CB312BF10928C78314B5F762798A53D543A014CAF8B297CFF8F2F937E8F3E010732102A8A44DB3D4C73EEEE11DFE54D2029103B776AA8A8D293A91D645977C9DF5F54474473045022100B3F8205578C6A68D3BBD27650F5D2E983718D502C250C5147F07B7EDD8E8583E02207B892818BD58E328C2797F15694A505937861586D527849065B582523E390B128114B3263BD0A9BF9DFDBBBBD07F536355FF477BF0E9E1F1"
		expectedSignAsHash = "D8CF5FC93CFE5E131A34599AFB7CE186A5B8D1B9F069E35F4634AD3B27837E35"
	)

	signAsTx := func() transaction.FlatTransaction {
		return transaction.FlatTransaction{
			"Account":         "rnUy2SHTrB9DubsPmkJZUXTf5FcNDGrYEA",
			"Amount":          "1000000000",
			"Destination":     "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			"Fee":             "50",
			"Sequence":        uint32(2),
			"TransactionType": "Payment",
		}
	}

	secpXAddrNoTag, err := secpWallet.GetXAddress(nil, false)
	require.NoError(t, err)

	signerAccountClassic := "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59"
	signerAccountXAddrNoTag := "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ"

	t.Run("pinned xrpl.js signAs vector with classic and untagged X-address", func(t *testing.T) {
		for _, tc := range []struct {
			name          string
			signerAccount string
		}{
			{name: "classic address", signerAccount: secpWallet.ClassicAddress.String()},
			{name: "untagged X-address", signerAccount: secpXAddrNoTag},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tx := signAsTx()
				original := clientinternal.CloneTransaction(tx)

				blob, txHash, err := secpWallet.MultisignAs(tx, tc.signerAccount)
				require.NoError(t, err)
				assert.Equal(t, expectedSignAsBlob, blob)
				assert.Equal(t, expectedSignAsHash, txHash)
				assert.Equal(t, original, map[string]any(tx), "MultisignAs must not mutate input")

				combined, err := xrpl.Multisign(blob)
				require.NoError(t, err)
				assert.Equal(t, blob, combined)
			})
		}
	})

	t.Run("regular key multisigning on behalf of another account", func(t *testing.T) {
		for _, tc := range []struct {
			name            string
			wallet          Wallet
			signerAccount   string
			expectedAccount string
		}{
			{
				name:            "ed25519 regular key with classic signer account",
				wallet:          edRegularKey,
				signerAccount:   signerAccountClassic,
				expectedAccount: signerAccountClassic,
			},
			{
				name:            "ed25519 regular key with untagged X-address signer account",
				wallet:          edRegularKey,
				signerAccount:   signerAccountXAddrNoTag,
				expectedAccount: signerAccountClassic,
			},
			{
				name:            "secp256k1 regular key with classic signer account",
				wallet:          secpRegularKey,
				signerAccount:   signerAccountClassic,
				expectedAccount: signerAccountClassic,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tx := signAsTx()
				blob, txHash, err := tc.wallet.MultisignAs(tx, tc.signerAccount)
				require.NoError(t, err)
				require.NotEmpty(t, txHash)

				decoded, err := binarycodec.Decode(blob)
				require.NoError(t, err)
				assert.Empty(t, decoded["SigningPubKey"])

				signers, ok := decoded["Signers"].([]any)
				require.True(t, ok)
				require.Len(t, signers, 1)
				signerObj := signers[0].(map[string]any)["Signer"].(map[string]any)
				assert.Equal(t, tc.expectedAccount, signerObj["Account"])
				assert.Equal(t, tc.wallet.PublicKey, signerObj["SigningPubKey"])
				assert.NotEmpty(t, signerObj["TxnSignature"])

				// Top-level xrpl.Multisign must cryptographically verify the regular-key signature.
				combined, err := xrpl.Multisign(blob)
				require.NoError(t, err)
				assert.Equal(t, blob, combined)
			})
		}
	})

	t.Run("signerAccount error wiring", func(t *testing.T) {
		for _, tc := range []struct {
			name          string
			signerAccount string
			expectedErr   error
		}{
			{name: "empty signerAccount", signerAccount: "", expectedErr: xrpl.ErrInvalidSigner},
			{name: "tagged X-address", signerAccount: "XV5sbjUmgPpvXv4ixFWZ5ptAYZ6PD2m4Er6SnvjVLpMWPjR", expectedErr: ErrAddressHasTag},
			{name: "zero account ID", signerAccount: "rrrrrrrrrrrrrrrrrrrrrhoLvTp", expectedErr: transaction.ErrSignerAccountZero},
		} {
			t.Run(tc.name, func(t *testing.T) {
				blob, txHash, err := secpWallet.MultisignAs(signAsTx(), tc.signerAccount)
				require.ErrorIs(t, err, tc.expectedErr)
				assert.Empty(t, blob)
				assert.Empty(t, txHash)
			})
		}
	})
}
