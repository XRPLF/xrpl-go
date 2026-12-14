package wallet

import (
	"strings"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerifyTransactionAndVerifySignature(t *testing.T) {
	t.Parallel()
	// Pinned secp256k1 vector from xrpl.js Wallet verification tests.
	const (
		xrplJSPubKey     = "030E58CDD076E798C84755590AAF6237CA8FAE821070A59F648B517A30DC6F589D"
		xrplJSSignedBlob = "1200002400000001614000000001312D0068400000000000000C7321030E58CDD076E798C84755590AAF6237CA8FAE821070A59F648B517A30DC6F589D74473045022100CAF99A63B241F5F62B456C68A593D2835397101533BB5D0C4DC17362AC22046F022016A2CA2CF56E777B10E43B56541A4C2FB553E7E298CDD39F7A8A844DA491E51D81142AF1861DEC1316AEEC995C94FF9E2165B1B784608314FDB08D07AAA0EB711793A3027304D688E10C3648"
		diffSecpPubKey   = "02F89EAEC7667B30F33D0687BBA86C3FE2A08CCA40A9186C5BDE2DAA6FA97A37D8"
	)

	xrplJSWallet := &Wallet{PublicKey: xrplJSPubKey}
	diffSecpWallet := &Wallet{PublicKey: diffSecpPubKey}

	edWallet1, err := FromSeed("sEd7io6yt5dFJrcePgRiFVHvmkJhJD1", "")
	require.NoError(t, err)
	edWallet2, err := FromSeed("sEdTLE1G6QVc8znymeRZD3s5oajQcY5", "")
	require.NoError(t, err)
	secpWallet, err := FromSeed("ss1x3KLrSvfg7irFc1D929WXZ7z9H", "")
	require.NoError(t, err)

	basePayment := func(account types.Address) map[string]any {
		return map[string]any{
			"TransactionType": "Payment",
			"Account":         account.String(),
			"Destination":     "rQ3PTWGLCbPz8ZCicV5tCX3xuymojTng5r",
			"Amount":          "20000000",
			"Sequence":        uint32(1),
			"Fee":             "12",
		}
	}

	edBlob, _, err := edWallet1.Sign(basePayment(edWallet1.ClassicAddress))
	require.NoError(t, err)
	secpBlob, _, err := secpWallet.Sign(basePayment(secpWallet.ClassicAddress))
	require.NoError(t, err)
	multisignedBlob, _, err := edWallet1.Multisign(basePayment(edWallet1.ClassicAddress))
	require.NoError(t, err)

	tamperBlob := func(t *testing.T, blob string, mutate func(map[string]any)) string {
		t.Helper()
		decoded, err := binarycodec.Decode(blob)
		require.NoError(t, err)
		mutate(decoded)
		encoded, err := binarycodec.Encode(decoded)
		require.NoError(t, err)
		return encoded
	}

	tamperedAmountBlob := tamperBlob(t, edBlob, func(m map[string]any) {
		m["Amount"] = "99999999"
	})
	tamperedPubKeyBlob := tamperBlob(t, xrplJSSignedBlob, func(m map[string]any) {
		m["SigningPubKey"] = diffSecpPubKey
	})
	missingSigBlob := tamperBlob(t, xrplJSSignedBlob, func(m map[string]any) {
		delete(m, "TxnSignature")
	})
	missingPubKeyBlob := tamperBlob(t, xrplJSSignedBlob, func(m map[string]any) {
		delete(m, "SigningPubKey")
	})
	mixedSigAndSignersBlob := tamperBlob(t, edBlob, func(m map[string]any) {
		m["Signers"] = []any{
			map[string]any{
				"Signer": map[string]any{
					"Account":       edWallet2.ClassicAddress.String(),
					"SigningPubKey": edWallet2.PublicKey,
					"TxnSignature":  "AABBCC",
				},
			},
		}
	})
	mixedSigAndSignersNoPubKeyBlob := tamperBlob(t, mixedSigAndSignersBlob, func(m map[string]any) {
		delete(m, "SigningPubKey")
	})
	malformedMultisignedBlob := tamperBlob(t, multisignedBlob, func(m map[string]any) {
		m["SigningPubKey"] = edWallet1.PublicKey
	})
	malformedEmbeddedPubKeyBlob := tamperBlob(t, edBlob, func(m map[string]any) {
		m["SigningPubKey"] = "AABB"
	})

	// Build a crafted blob where SigningPubKey names edWallet2, but TxnSignature was produced by edWallet1.
	forgedTx := basePayment(edWallet1.ClassicAddress)
	forgedTx["SigningPubKey"] = edWallet2.PublicKey
	forgedSigningHex, err := binarycodec.EncodeForSigning(forgedTx)
	require.NoError(t, err)
	forgedSig, err := edWallet1.ComputeSignature(forgedSigningHex)
	require.NoError(t, err)
	forgedTx["TxnSignature"] = forgedSig
	forgedMismatchBlob, err := binarycodec.Encode(forgedTx)
	require.NoError(t, err)

	// Build standalone inner Batch transactions (signed and unsigned, both illegal standalone).
	unsignedInnerBatchTx := basePayment(edWallet1.ClassicAddress)
	unsignedInnerBatchTx["Flags"] = uint32(types.TfInnerBatchTxn)
	unsignedInnerBatchTx["SigningPubKey"] = ""
	unsignedInnerBatchBlob, err := binarycodec.Encode(unsignedInnerBatchTx)
	require.NoError(t, err)

	signedInnerBatchTx := basePayment(edWallet1.ClassicAddress)
	signedInnerBatchTx["Flags"] = uint32(types.TfInnerBatchTxn)
	signedInnerBatchTx["SigningPubKey"] = edWallet1.PublicKey
	signedInnerBatchHex, err := binarycodec.EncodeForSigning(signedInnerBatchTx)
	require.NoError(t, err)
	signedInnerBatchSig, err := edWallet1.ComputeSignature(signedInnerBatchHex)
	require.NoError(t, err)
	signedInnerBatchTx["TxnSignature"] = signedInnerBatchSig
	signedInnerBatchBlob, err := binarycodec.Encode(signedInnerBatchTx)
	require.NoError(t, err)

	t.Run("VerifySignature", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name      string
			blob      string
			wantValid bool
		}{
			{name: "pass - pinned xrpl.js secp256k1 blob", blob: xrplJSSignedBlob, wantValid: true},
			{name: "pass - freshly signed ed25519 blob", blob: edBlob, wantValid: true},
			{name: "pass - freshly signed secp256k1 blob", blob: secpBlob, wantValid: true},
			{name: "false - tampered Amount", blob: tamperedAmountBlob, wantValid: false},
			{name: "false - replaced SigningPubKey", blob: tamperedPubKeyBlob, wantValid: false},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				valid, err := VerifySignature(tc.blob)
				require.NoError(t, err)
				assert.Equal(t, tc.wantValid, valid)
			})
		}

		t.Run("fail - malformed embedded SigningPubKey", func(t *testing.T) {
			t.Parallel()

			valid, err := VerifySignature(malformedEmbeddedPubKeyBlob)
			require.ErrorIs(t, err, keypairs.ErrInvalidPublicKeyFormat)
			assert.False(t, valid)
		})
	})

	t.Run("VerifyTransaction", func(t *testing.T) {
		t.Parallel()

		lowercaseXRPLJSWallet := &Wallet{PublicKey: strings.ToLower(xrplJSPubKey)}

		testCases := []struct {
			name      string
			wallet    *Wallet
			blob      string
			wantValid bool
		}{
			{name: "pass - pinned xrpl.js secp256k1 wallet", wallet: xrplJSWallet, blob: xrplJSSignedBlob, wantValid: true},
			{name: "pass - lowercase wallet public key matches embedded SigningPubKey", wallet: lowercaseXRPLJSWallet, blob: xrplJSSignedBlob, wantValid: true},
			{name: "false - different secp256k1 wallet on pinned xrpl.js blob", wallet: diffSecpWallet, blob: xrplJSSignedBlob, wantValid: false},
			{name: "pass - ed25519 wallet verifies own blob", wallet: &edWallet1, blob: edBlob, wantValid: true},
			{name: "false - different ed25519 wallet", wallet: &edWallet2, blob: edBlob, wantValid: false},
			{name: "false - secp256k1 wallet against ed25519 blob", wallet: &secpWallet, blob: edBlob, wantValid: false},
			{name: "pass - secp256k1 wallet verifies own blob", wallet: &secpWallet, blob: secpBlob, wantValid: true},
			{name: "false - ed25519 wallet against secp256k1 blob", wallet: &edWallet1, blob: secpBlob, wantValid: false},
			{name: "false - tampered Amount", wallet: &edWallet1, blob: tamperedAmountBlob, wantValid: false},
			{name: "false - mismatched SigningPubKey signed by wallet private key", wallet: &edWallet1, blob: forgedMismatchBlob, wantValid: false},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				valid, err := tc.wallet.VerifyTransaction(tc.blob)
				require.NoError(t, err)
				assert.Equal(t, tc.wantValid, valid)
			})
		}
	})

	t.Run("shared malformed and incomplete blob errors", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name        string
			blob        string
			expectedErr error
		}{
			{name: "fail - empty blob", blob: "", expectedErr: ErrEmptyTransactionBlob},
			{name: "fail - missing TxnSignature", blob: missingSigBlob, expectedErr: ErrMissingTxnSignature},
			{name: "fail - multisigned blob has no TxnSignature", blob: multisignedBlob, expectedErr: ErrMissingTxnSignature},
			{name: "fail - missing SigningPubKey", blob: missingPubKeyBlob, expectedErr: ErrMissingSigningPubKey},
			{name: "fail - mixed TxnSignature and Signers", blob: mixedSigAndSignersBlob, expectedErr: ErrInvalidSignedTransaction},
			{name: "fail - mixed TxnSignature and Signers without SigningPubKey", blob: mixedSigAndSignersNoPubKeyBlob, expectedErr: ErrInvalidSignedTransaction},
			{name: "fail - malformed multisigned blob with non-empty SigningPubKey", blob: malformedMultisignedBlob, expectedErr: ErrInvalidSignedTransaction},
			{name: "fail - standalone signed TfInnerBatchTxn", blob: signedInnerBatchBlob, expectedErr: ErrInvalidSignedTransaction},
			{name: "fail - standalone unsigned TfInnerBatchTxn", blob: unsignedInnerBatchBlob, expectedErr: ErrInvalidSignedTransaction},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				valid, err := VerifySignature(tc.blob)
				require.ErrorIs(t, err, tc.expectedErr)
				assert.False(t, valid)

				valid, err = xrplJSWallet.VerifyTransaction(tc.blob)
				require.ErrorIs(t, err, tc.expectedErr)
				assert.False(t, valid)
			})
		}

		t.Run("fail - malformed hex blob", func(t *testing.T) {
			t.Parallel()

			valid, err := VerifySignature("not-valid-hex")
			require.Error(t, err)
			assert.False(t, valid)

			valid, err = xrplJSWallet.VerifyTransaction("not-valid-hex")
			require.Error(t, err)
			assert.False(t, valid)
		})
	})

	t.Run("issued currency round-trip", func(t *testing.T) {
		t.Parallel()

		currencies := []string{
			"USD",
			"usd",
			"xrP",
			"0xA",
			"0100000000000000000000005553440000000000",
			"0001000000000000000000000000000000000000",
		}
		wallets := []struct {
			name   string
			wallet *Wallet
		}{
			{name: "ed25519", wallet: &edWallet1},
			{name: "secp256k1", wallet: &secpWallet},
		}

		for _, w := range wallets {
			for _, currency := range currencies {
				t.Run(w.name+"/"+currency, func(t *testing.T) {
					t.Parallel()

					tx := basePayment(w.wallet.ClassicAddress)
					tx["Amount"] = map[string]any{
						"value":    "10",
						"currency": currency,
						"issuer":   "rQ3PTWGLCbPz8ZCicV5tCX3xuymojTng5r",
					}

					blob, _, err := w.wallet.Sign(tx)
					require.NoError(t, err)

					valid, err := VerifySignature(blob)
					require.NoError(t, err)
					assert.True(t, valid)

					valid, err = w.wallet.VerifyTransaction(blob)
					require.NoError(t, err)
					assert.True(t, valid)
				})
			}
		}
	})

	t.Run("VerifyTransaction invalid wallet public keys", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name        string
			wallet      *Wallet
			blob        string
			expectedErr error
		}{
			{name: "empty PublicKey", wallet: &Wallet{}, blob: xrplJSSignedBlob, expectedErr: keypairs.ErrInvalidPublicKeyFormat},
			{name: "malformed PublicKey", wallet: &Wallet{PublicKey: "not-a-valid-key"}, blob: xrplJSSignedBlob, expectedErr: keypairs.ErrInvalidPublicKeyFormat},
			{name: "invalid PublicKey with empty blob returns blob error first", wallet: &Wallet{}, blob: "", expectedErr: ErrEmptyTransactionBlob},
			{name: "invalid PublicKey with unsigned blob returns blob error first", wallet: &Wallet{}, blob: missingSigBlob, expectedErr: ErrMissingTxnSignature},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				valid, err := tc.wallet.VerifyTransaction(tc.blob)
				require.ErrorIs(t, err, tc.expectedErr)
				assert.False(t, valid)
			})
		}
	})
}
