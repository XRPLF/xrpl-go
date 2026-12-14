package wallet

import (
	"testing"

	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/stretchr/testify/require"
)

func TestAuthorizeChannel(t *testing.T) {
	// SECP256K1
	secpWallet, err := FromSeed("snGHNrPbHrdUcszeuDEigMdC1Lyyd", "")
	require.NoError(t, err)

	// ED25519
	edWallet, err := FromSeed("sEdSuqBPSQaood2DmNYVkwWTn1oQTj2", "")
	require.NoError(t, err)

	validChannelID := "5DB01B7FFED6B67E6B0414DED11E051D2EE2B7619CE0EAA6286D67A3A4D5BDB3"
	validAmount := "1000000"

	tc := []struct {
		name        string
		wallet      Wallet
		channelID   string
		amount      string
		expectedSig string
		expectError bool
		expectedErr error
	}{
		{
			name:        "pass - succeeds with secp256k1 seed",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      validAmount,
			expectedSig: "304402204E7052F33DDAFAAA55C9F5B132A5E50EE95B2CF68C0902F61DFE77299BC893740220353640B951DCD24371C16868B3F91B78D38B6F3FD1E826413CDF891FA8250AAC",
			expectError: false,
		},
		{
			name:        "pass - succeeds with ed25519 seed",
			wallet:      edWallet,
			channelID:   validChannelID,
			amount:      validAmount,
			expectedSig: "7E1C217A3E4B3C107B7A356E665088B4FBA6464C48C58267BEF64975E3375EA338AE22E6714E3F5E734AE33E6B97AAD59058E1E196C1F92346FC1498D0674404",
			expectError: false,
		},
		{
			name:        "pass - different amounts with secp256k1",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      "5000000",
			expectedSig: "304402202DF006FDE665C8A15628991A946629DDD08F7677E75C54619A96E9872BCC615F02206689262B5F102992346E5D84CA4EC73E947906073E4B2873DCDBEE54AFE948C3",
			expectError: false,
		},
		{
			name:        "pass - different amounts with ed25519",
			wallet:      edWallet,
			channelID:   validChannelID,
			amount:      "5000000",
			expectedSig: "AEEFCF001061F4E0368805B8A56D116EA8B9E4879A69C5B56A5B7E0F6ABD63E63341D56247192104012BC6AAEA71B1C97E466F47DA0736EFAD462481B165FB0E",
			expectError: false,
		},
		{
			name:        "pass - zero amount",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      "0",
			expectedSig: "3044022069888D92E1F4104FAD7BA66D8DA69278E579FE6EDAF32E87ACF481A6383C4AEB02204E0286429FF9842724627A08EAFD1A8356A6B36994DA6F386D2363C5D3AAFE7C",
			expectError: false,
		},
		{
			name:        "fail - exceeds max native drops (1e17 + 1)",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      "100000000000000001",
			expectedSig: "",
			expectError: true,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "fail - exceeds uint64 max",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      "18446744073709551616",
			expectedSig: "",
			expectError: true,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "fail - negative amount",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      "-1",
			expectedSig: "",
			expectError: true,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "fail - decimal amount",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      "1.5",
			expectedSig: "",
			expectError: true,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "fail - leading plus",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      "+1000",
			expectedSig: "",
			expectError: true,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "fail - scientific notation",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      "1e6",
			expectedSig: "",
			expectError: true,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "fail - fails with invalid channel ID format",
			wallet:      secpWallet,
			channelID:   "invalid-id",
			amount:      validAmount,
			expectedSig: "",
			expectError: true,
		},
		{
			name:        "fail - fails with invalid amount format",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      "invalid-amount",
			expectedSig: "",
			expectError: true,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "fail - empty channel ID",
			wallet:      secpWallet,
			channelID:   "",
			amount:      validAmount,
			expectedSig: "",
			expectError: true,
		},
		{
			name:        "fail - empty amount",
			wallet:      secpWallet,
			channelID:   validChannelID,
			amount:      "",
			expectedSig: "",
			expectError: true,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "fail - channel ID too short",
			wallet:      secpWallet,
			channelID:   "5DB01B7FFED6B67E6B0414DED11E051D2EE2B7619CE0EAA6286D67A3A4D5BDB",
			amount:      validAmount,
			expectedSig: "",
			expectError: true,
		},
		{
			name:        "fail - channel ID too long",
			wallet:      secpWallet,
			channelID:   "5DB01B7FFED6B67E6B0414DED11E051D2EE2B7619CE0EAA6286D67A3A4D5BDB3A",
			amount:      validAmount,
			expectedSig: "",
			expectError: true,
		},
		{
			name:        "fail - channel ID with invalid hex characters",
			wallet:      secpWallet,
			channelID:   "5DB01B7FFED6B67E6B0414DED11E051D2EE2B7619CE0EAA6286D67A3A4D5BDBG",
			amount:      validAmount,
			expectedSig: "",
			expectError: true,
		},
	}

	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			signature, err := AuthorizeChannel(tt.channelID, tt.amount, tt.wallet)
			if tt.expectError {
				require.Error(t, err)
				if tt.expectedErr != nil {
					require.ErrorIs(t, err, tt.expectedErr)
				}
				require.Empty(t, signature)
			} else {
				require.NoError(t, err)
				require.NotEmpty(t, signature)
				require.Equal(t, tt.expectedSig, signature)
			}
		})
	}
}

func TestVerifyPaymentChannelClaim(t *testing.T) {
	secpWallet, err := FromSeed("snGHNrPbHrdUcszeuDEigMdC1Lyyd", "")
	require.NoError(t, err)
	otherSecpWallet, err := FromSeed("snoPBrXtMeMyMHUVTgbuqAfg1SUTb", "")
	require.NoError(t, err)

	edWallet, err := FromSeed("sEdSuqBPSQaood2DmNYVkwWTn1oQTj2", "")
	require.NoError(t, err)
	otherEdWallet, err := FromSeed("sEdSKaCy2JT7JaM7v95H9SxkhP9wS2r", "")
	require.NoError(t, err)

	const (
		channelID      = "5DB01B7FFED6B67E6B0414DED11E051D2EE2B7619CE0EAA6286D67A3A4D5BDB3"
		otherChannelID = "3E18C05AD40319B809520F1A136370C4075321B285217323396D6FD9EE1E9037"
	)

	t.Run("round-trip secp256k1 and ed25519 across boundary drop amounts", func(t *testing.T) {
		wallets := []struct {
			name   string
			wallet Wallet
		}{
			{name: "secp256k1", wallet: secpWallet},
			{name: "ed25519", wallet: edWallet},
		}
		amounts := []string{
			"0",
			"1000000",
			"72057594037927936",  // 2^56
			"100000000000000000", // 1e17 (MaxNativeDrops)
		}

		for _, w := range wallets {
			for _, amount := range amounts {
				t.Run(w.name+"/"+amount, func(t *testing.T) {
					sig, err := AuthorizeChannel(channelID, amount, w.wallet)
					require.NoError(t, err)

					ok, err := VerifyPaymentChannelClaim(channelID, amount, sig, w.wallet.PublicKey)
					require.NoError(t, err)
					require.True(t, ok)
				})
			}
		}
	})

	t.Run("xrpl.js pinned fixture parity", func(t *testing.T) {
		// From xrpl.js test/fixtures/requests/signPaymentChannelClaim.json &
		// test/fixtures/responses/signPaymentChannelClaim.json (amount ".00001" XRP = 10 drops).
		const (
			jsPinnedSig     = "3045022100B5C54654221F154347679B97AE7791CBEF5E6772A3F894F9C781B8F1B400F89F022021E466D29DC5AEB5DFAFC76E8A88D2E388EBD25A84143B6AC3B647F479CB89B7"
			jsPinnedSecpSig = "304402204E7052F33DDAFAAA55C9F5B132A5E50EE95B2CF68C0902F61DFE77299BC893740220353640B951DCD24371C16868B3F91B78D38B6F3FD1E826413CDF891FA8250AAC"
			jsPinnedEdSig   = "7E1C217A3E4B3C107B7A356E665088B4FBA6464C48C58267BEF64975E3375EA338AE22E6714E3F5E734AE33E6B97AAD59058E1E196C1F92346FC1498D0674404"
		)
		jsWallet := Wallet{
			PrivateKey: "00ACCD3309DB14D1A4FC9B1DAE608031F4408C85C73EE05E035B7DC8B25840107A",
			PublicKey:  "02F89EAEC7667B30F33D0687BBA86C3FE2A08CCA40A9186C5BDE2DAA6FA97A37D8",
		}
		wrongPubKey := "03A6523FE4281DA48A6FD77FAF3CB77F5C7001ABA0B32BCEDE0369AC009758D7D9"

		sig, err := AuthorizeChannel(otherChannelID, "10", jsWallet)
		require.NoError(t, err)
		require.Equal(t, jsPinnedSig, sig)

		ok, err := VerifyPaymentChannelClaim(otherChannelID, "10", jsPinnedSig, jsWallet.PublicKey)
		require.NoError(t, err)
		require.True(t, ok)

		ok, err = VerifyPaymentChannelClaim(otherChannelID, "10", jsPinnedSig, wrongPubKey)
		require.NoError(t, err)
		require.False(t, ok)

		// Verify pinned authorizeChannel.test.ts fixtures (secp256k1 & ed25519).
		ok, err = VerifyPaymentChannelClaim(channelID, "1000000", jsPinnedSecpSig, secpWallet.PublicKey)
		require.NoError(t, err)
		require.True(t, ok)

		ok, err = VerifyPaymentChannelClaim(channelID, "1000000", jsPinnedEdSig, edWallet.PublicKey)
		require.NoError(t, err)
		require.True(t, ok)

		// Min and max XRP amounts with the xrpl.js keypair.
		for _, amount := range []string{"0", "100000000000000000"} {
			sig, err := AuthorizeChannel(otherChannelID, amount, jsWallet)
			require.NoError(t, err)

			ok, err := VerifyPaymentChannelClaim(otherChannelID, amount, sig, jsWallet.PublicKey)
			require.NoError(t, err)
			require.True(t, ok)

			ok, err = VerifyPaymentChannelClaim(otherChannelID, amount, sig, wrongPubKey)
			require.NoError(t, err)
			require.False(t, ok)
		}
	})

	secpSig, err := AuthorizeChannel(channelID, "1000000", secpWallet)
	require.NoError(t, err)
	edSig, err := AuthorizeChannel(channelID, "1000000", edWallet)
	require.NoError(t, err)

	// Flip the last hex nibble of edSig to produce a valid-hex but tampered signature.
	tamperedEdSig := edSig[:len(edSig)-1] + "5"
	if edSig[len(edSig)-1] == '5' {
		tamperedEdSig = edSig[:len(edSig)-1] + "6"
	}

	tests := []struct {
		name        string
		channelID   string
		amount      string
		signature   string
		publicKey   string
		expected    bool
		expectedErr error
	}{
		{
			name:      "fail verification - tampered amount (secp256k1)",
			channelID: channelID,
			amount:    "1000001",
			signature: secpSig,
			publicKey: secpWallet.PublicKey,
			expected:  false,
		},
		{
			name:      "fail verification - tampered channelID (ed25519)",
			channelID: otherChannelID,
			amount:    "1000000",
			signature: edSig,
			publicKey: edWallet.PublicKey,
			expected:  false,
		},
		{
			name:      "fail verification - wrong secp256k1 public key",
			channelID: channelID,
			amount:    "1000000",
			signature: secpSig,
			publicKey: otherSecpWallet.PublicKey,
			expected:  false,
		},
		{
			name:      "fail verification - wrong ed25519 public key",
			channelID: channelID,
			amount:    "1000000",
			signature: edSig,
			publicKey: otherEdWallet.PublicKey,
			expected:  false,
		},
		{
			name:      "fail verification - tampered signature bytes",
			channelID: channelID,
			amount:    "1000000",
			signature: tamperedEdSig,
			publicKey: edWallet.PublicKey,
			expected:  false,
		},
		{
			name:        "error - negative amount",
			channelID:   channelID,
			amount:      "-1",
			signature:   secpSig,
			publicKey:   secpWallet.PublicKey,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "error - amount exceeds max native drops",
			channelID:   channelID,
			amount:      "100000000000000001",
			signature:   secpSig,
			publicKey:   secpWallet.PublicKey,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "error - amount exceeds uint64 max",
			channelID:   channelID,
			amount:      "18446744073709551616",
			signature:   secpSig,
			publicKey:   secpWallet.PublicKey,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "error - fractional amount",
			channelID:   channelID,
			amount:      "1.5",
			signature:   secpSig,
			publicKey:   secpWallet.PublicKey,
			expectedErr: ErrInvalidPaymentChannelClaimAmount,
		},
		{
			name:        "error - empty signature",
			channelID:   channelID,
			amount:      "1000000",
			signature:   "",
			publicKey:   secpWallet.PublicKey,
			expectedErr: ErrInvalidPaymentChannelClaimSignature,
		},
		{
			name:        "error - non-hex signature",
			channelID:   channelID,
			amount:      "1000000",
			signature:   "ZZZZ",
			publicKey:   secpWallet.PublicKey,
			expectedErr: ErrInvalidPaymentChannelClaimSignature,
		},
		{
			name:        "error - odd-length hex signature",
			channelID:   channelID,
			amount:      "1000000",
			signature:   "ABC",
			publicKey:   secpWallet.PublicKey,
			expectedErr: ErrInvalidPaymentChannelClaimSignature,
		},
		{
			name:        "error - invalid public key",
			channelID:   channelID,
			amount:      "1000000",
			signature:   secpSig,
			publicKey:   "not-a-public-key",
			expectedErr: keypairs.ErrInvalidPublicKeyFormat,
		},
		{
			name:        "error - weak ed25519 small-order identity public key with forged signature",
			channelID:   channelID,
			amount:      "1000000",
			signature:   "01000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000",
			publicKey:   "ED0100000000000000000000000000000000000000000000000000000000000000",
			expectedErr: keypairs.ErrInvalidPublicKeyFormat,
		},
		{
			name:        "error - weak ed25519 non-canonical y public key",
			channelID:   channelID,
			amount:      "1000000",
			signature:   edSig,
			publicKey:   "EDEDFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF7F",
			expectedErr: keypairs.ErrInvalidPublicKeyFormat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := VerifyPaymentChannelClaim(tt.channelID, tt.amount, tt.signature, tt.publicKey)
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.False(t, ok)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.expected, ok)
		})
	}

	t.Run("error - invalid channel ID", func(t *testing.T) {
		ok, err := VerifyPaymentChannelClaim("invalid-id", "1000000", secpSig, secpWallet.PublicKey)
		require.ErrorContains(t, err, "encode payment channel claim")
		require.False(t, ok)
	})
}
