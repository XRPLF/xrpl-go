package elgamal_test

import (
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/confidential/elgamal"
	xrplcrypto "github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/pkg/mptsizes"
	"github.com/stretchr/testify/require"
)

func TestDeriveKeypair(t *testing.T) {
	t.Parallel()

	entropy := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	secpSeed, err := addresscodec.EncodeSeed(entropy, xrplcrypto.SECP256K1())
	require.NoError(t, err)
	edSeed, err := addresscodec.EncodeSeed(entropy, xrplcrypto.ED25519())
	require.NoError(t, err)

	tests := []struct {
		name     string
		seed     string
		wantPriv string
		wantPub  string
	}{
		{
			name:     "secp256k1 family seed matches ripple-keypairs vector",
			seed:     "sh3pdwcaoo7vt5rtrEZJ7a75LnDo3",
			wantPriv: "204795bcab502d01c06b2c700936204b26c58d7048d3d4dbfe890ba05ba1d68d",
			wantPub:  "03a947d71477652c445b20f5226faa4df6cd716786e17d016e9a37fba5379af02b",
		},
		{
			name:     "ed25519 family seed with same entropy matches secp256k1 vector",
			seed:     "sEdTjrdnJaPE2NNjmavQqXQdrf71NiH",
			wantPriv: "204795bcab502d01c06b2c700936204b26c58d7048d3d4dbfe890ba05ba1d68d",
			wantPub:  "03a947d71477652c445b20f5226faa4df6cd716786e17d016e9a37fba5379af02b",
		},
		{
			name:     "secp256k1 seed from known entropy",
			seed:     secpSeed,
			wantPriv: "d78b9735c3f26501c7337b8a5727fd53a6efdbc6aa55984f098488561f985e23",
			wantPub:  "030d58eb48b4420b1f7b9df55087e0e29fef0e8468f9a6825b01ca2c361042d435",
		},
		{
			name:     "ed25519 seed with same entropy forces secp256k1",
			seed:     edSeed,
			wantPriv: "d78b9735c3f26501c7337b8a5727fd53a6efdbc6aa55984f098488561f985e23",
			wantPub:  "030d58eb48b4420b1f7b9df55087e0e29fef0e8468f9a6825b01ca2c361042d435",
		},
		{
			name:     "genesis family seed",
			seed:     "snoPBrXtMeMyMHUVTgbuqAfg1SUTb",
			wantPriv: "1acaaedece405b2a958212629e16f2eb46b153eee94cdd350fdeff52795525b7",
			wantPub:  "0330e7fc9d56bb25d6893ba3f317ae5bcf33b3291bd63db32654a313222f7fd020",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			kp, err := elgamal.DeriveKeypair(tt.seed)
			require.NoError(t, err)
			require.Len(t, kp.PrivKeyHex, mptsizes.PrivKeySize*2)
			require.Len(t, kp.PubKeyHex, mptsizes.PubKeySize*2)
			require.Contains(t, []string{"02", "03"}, kp.PubKeyHex[:2])
			require.Equal(t, tt.wantPriv, kp.PrivKeyHex)
			require.Equal(t, tt.wantPub, kp.PubKeyHex)

			// Calling again with the same seed yields the exact same keypair.
			again, err := elgamal.DeriveKeypair(tt.seed)
			require.NoError(t, err)
			require.Equal(t, kp, again)
		})
	}
}

func TestDeriveKeypairErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		seed    string
		wantErr error
	}{
		{
			name:    "empty seed",
			seed:    "",
			wantErr: addresscodec.ErrInvalidSeed,
		},
		{
			name:    "malformed seed",
			seed:    "sSensitiveSeedMaterial",
			wantErr: addresscodec.ErrInvalidSeed,
		},
		{
			name:    "wrong seed length",
			seed:    addresscodec.Base58CheckEncode(nil, addresscodec.FamilySeedPrefix),
			wantErr: addresscodec.ErrInvalidSeedLength,
		},
		{
			name:    "wrong seed prefix",
			seed:    addresscodec.Base58CheckEncode([]byte("random"), 0x22),
			wantErr: addresscodec.ErrInvalidSeedPrefix,
		},
		{
			name:    "hex key instead of family seed",
			seed:    "ED4924A9045FE5ED8B22BAA7B6229A72A287CCF3EA287AADD3A032A24C0F008F",
			wantErr: addresscodec.ErrInvalidSeed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			kp, err := elgamal.DeriveKeypair(tt.seed)
			require.Empty(t, kp)
			require.ErrorIs(t, err, elgamal.ErrInvalidSeed)
			require.ErrorIs(t, err, tt.wantErr)
			if tt.seed != "" {
				require.NotContains(t, err.Error(), tt.seed)
			}
		})
	}
}
