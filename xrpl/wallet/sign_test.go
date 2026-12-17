package wallet

import (
	"maps"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSign(t *testing.T) {
	t.Parallel()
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
			t.Parallel()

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

func TestSignRejectsWrongAccount(t *testing.T) {
	t.Parallel()

	w, err := FromSeed("sEd7io6yt5dFJrcePgRiFVHvmkJhJD1", "")
	require.NoError(t, err)
	account := w.ClassicAddress.String()
	xAddress, err := w.GetXAddress(nil, false)
	require.NoError(t, err)
	const other = "rUAi7pipxGpYfPNg3LtPcf2ApiS8aw9A93"
	for _, tc := range []struct {
		name        string
		tx          transaction.FlatTransaction
		expectedErr error
	}{
		{"wrong account", transaction.FlatTransaction{"TransactionType": "AccountSet", "Account": other}, ErrSignerAccountMismatch},
		{"delegate takes precedence", transaction.FlatTransaction{"TransactionType": "AccountSet", "Account": account, "Delegate": other}, ErrSignerAccountMismatch},
		{"missing account with delegate", transaction.FlatTransaction{"TransactionType": "AccountSet", "Delegate": account}, transaction.ErrInvalidAccount},
		{"null delegate", transaction.FlatTransaction{"TransactionType": "AccountSet", "Account": account, "Delegate": nil}, transaction.ErrInvalidDelegate},
		{"delegate equals account", transaction.FlatTransaction{"TransactionType": "AccountSet", "Account": account, "Delegate": account}, transaction.ErrDelegateAccountConflict},
		{"delegate is account X-address", transaction.FlatTransaction{"TransactionType": "AccountSet", "Account": account, "Delegate": xAddress}, transaction.ErrDelegateAccountConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			blob, hash, err := w.Sign(tc.tx)
			require.ErrorIs(t, err, tc.expectedErr)
			assert.Empty(t, blob)
			assert.Empty(t, hash)
		})
	}
}

func TestSignWithRegularKey(t *testing.T) {
	t.Parallel()

	const master = "rUAi7pipxGpYfPNg3LtPcf2ApiS8aw9A93"
	w, err := FromSeed("sEd7io6yt5dFJrcePgRiFVHvmkJhJD1", master)
	require.NoError(t, err)
	xAddress, err := w.GetXAddress(nil, false)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		tx   transaction.FlatTransaction
	}{
		{"account", transaction.FlatTransaction{"TransactionType": "AccountSet", "Account": master}},
		{"delegate", transaction.FlatTransaction{"TransactionType": "AccountSet", "Account": "raJB6EHNSJa3jV7FqWNrAhcL6FEDE3PGc5", "Delegate": xAddress}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := w.Sign(tc.tx)
			require.NoError(t, err)
		})
	}
}

func TestSignRejectsMalformedAccount(t *testing.T) {
	t.Parallel()

	w, err := FromSeed("sEd7io6yt5dFJrcePgRiFVHvmkJhJD1", "")
	require.NoError(t, err)

	_, _, err = w.Sign(transaction.FlatTransaction{"TransactionType": "AccountSet", "Account": "not-an-address"})
	require.ErrorIs(t, err, transaction.ErrInvalidAccount)
	require.ErrorIs(t, err, addresscodec.ErrInvalidAddressFormat)
	require.NotErrorIs(t, err, ErrSignerAccountMismatch)
}

func TestSignRejectsMissingWalletAddress(t *testing.T) {
	t.Parallel()

	w := &Wallet{}
	_, _, err := w.Sign(transaction.FlatTransaction{"TransactionType": "AccountSet", "Account": "rUAi7pipxGpYfPNg3LtPcf2ApiS8aw9A93"})
	require.ErrorIs(t, err, addresscodec.ErrInvalidAddressFormat)
	require.NotErrorIs(t, err, ErrSignerAccountMismatch)
}

func TestSignMatchesWalletByAccountID(t *testing.T) {
	t.Parallel()

	w, err := FromSeed("sEd7io6yt5dFJrcePgRiFVHvmkJhJD1", "")
	require.NoError(t, err)
	account := w.ClassicAddress.String()
	xAddress, err := w.GetXAddress(nil, false)
	require.NoError(t, err)
	w.ClassicAddress = types.Address(xAddress)

	_, _, err = w.Sign(transaction.FlatTransaction{"TransactionType": "AccountSet", "Account": account})
	require.NoError(t, err)
}

func TestSignRejectsNilTransaction(t *testing.T) {
	t.Parallel()

	wallet := &Wallet{}

	blob, hash, err := wallet.Sign(nil)

	require.ErrorIs(t, err, ErrNilTransaction)
	assert.Empty(t, blob)
	assert.Empty(t, hash)
}

func TestMultisignDoesNotMutateInput(t *testing.T) {
	t.Parallel()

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
	t.Parallel()

	wallet := &Wallet{}

	blob, hash, err := wallet.Multisign(nil)

	require.ErrorIs(t, err, ErrNilTransaction)
	assert.Empty(t, blob)
	assert.Empty(t, hash)
}

func TestMultisignAsRejectsNilTransaction(t *testing.T) {
	t.Parallel()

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
	t.Parallel()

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
			t.Parallel()

			tx, memosBefore := buildTx()
			contentsBefore := clientinternal.CloneTransaction(tx)["Memos"]

			_, _, err := method.sign(tx)
			require.NoError(t, err)

			memosAfter, ok := tx["Memos"].([]any)
			require.True(t, ok, "Memos must still be []any in the input map")
			assert.Same(t, &memosBefore[0], &memosAfter[0], "%s must preserve nested slice identity (shallow copy)", method.name)
			assert.Equal(t, contentsBefore, memosAfter, "%s must not mutate nested slice contents", method.name)
		})
	}
}

func TestMultisignAs(t *testing.T) {
	t.Parallel()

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
		t.Parallel()

		for _, tc := range []struct {
			name          string
			signerAccount string
		}{
			{name: "classic address", signerAccount: secpWallet.ClassicAddress.String()},
			{name: "untagged X-address", signerAccount: secpXAddrNoTag},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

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

		t.Run("Multisign normalizes untagged X-address ClassicAddress", func(t *testing.T) {
			t.Parallel()

			w := secpWallet
			w.ClassicAddress = types.Address(secpXAddrNoTag)
			blob, txHash, err := w.Multisign(signAsTx())
			require.NoError(t, err)
			assert.Equal(t, expectedSignAsBlob, blob)
			assert.Equal(t, expectedSignAsHash, txHash)
		})
	})

	t.Run("regular key multisigning on behalf of another account", func(t *testing.T) {
		t.Parallel()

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
				t.Parallel()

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
		t.Parallel()

		for _, tc := range []struct {
			name          string
			signerAccount string
			expectedErrs  []error
		}{
			{name: "empty signerAccount", signerAccount: "", expectedErrs: []error{xrpl.ErrInvalidSigner}},
			{name: "tagged X-address", signerAccount: "XV5sbjUmgPpvXv4ixFWZ5ptAYZ6PD2m4Er6SnvjVLpMWPjR", expectedErrs: []error{xrpl.ErrInvalidSigner, ErrAddressHasTag}},
			{name: "zero account ID", signerAccount: "rrrrrrrrrrrrrrrrrrrrrhoLvTp", expectedErrs: []error{transaction.ErrSignerAccountZero}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				blob, txHash, err := secpWallet.MultisignAs(signAsTx(), tc.signerAccount)
				for _, expectedErr := range tc.expectedErrs {
					require.ErrorIs(t, err, expectedErr)
				}
				assert.Empty(t, blob)
				assert.Empty(t, txHash)

				w := secpWallet
				w.ClassicAddress = types.Address(tc.signerAccount)
				blob, txHash, err = w.Multisign(signAsTx())
				for _, expectedErr := range tc.expectedErrs {
					require.ErrorIs(t, err, expectedErr)
				}
				assert.Empty(t, blob)
				assert.Empty(t, txHash)
			})
		}
	})
}
