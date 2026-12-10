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
			wantPriv: "204795BCAB502D01C06B2C700936204B26C58D7048D3D4DBFE890BA05BA1D68D",
			wantPub:  "03A947D71477652C445B20F5226FAA4DF6CD716786E17D016E9A37FBA5379AF02B",
		},
		{
			name:     "ed25519 family seed with same entropy matches secp256k1 vector",
			seed:     "sEdTjrdnJaPE2NNjmavQqXQdrf71NiH",
			wantPriv: "204795BCAB502D01C06B2C700936204B26C58D7048D3D4DBFE890BA05BA1D68D",
			wantPub:  "03A947D71477652C445B20F5226FAA4DF6CD716786E17D016E9A37FBA5379AF02B",
		},
		{
			name:     "secp256k1 seed from known entropy",
			seed:     secpSeed,
			wantPriv: "D78B9735C3F26501C7337B8A5727FD53A6EFDBC6AA55984F098488561F985E23",
			wantPub:  "030D58EB48B4420B1F7B9DF55087E0E29FEF0E8468F9A6825B01CA2C361042D435",
		},
		{
			name:     "ed25519 seed with same entropy forces secp256k1",
			seed:     edSeed,
			wantPriv: "D78B9735C3F26501C7337B8A5727FD53A6EFDBC6AA55984F098488561F985E23",
			wantPub:  "030D58EB48B4420B1F7B9DF55087E0E29FEF0E8468F9A6825B01CA2C361042D435",
		},
		{
			name:     "genesis family seed",
			seed:     "snoPBrXtMeMyMHUVTgbuqAfg1SUTb",
			wantPriv: "1ACAAEDECE405B2A958212629E16F2EB46B153EEE94CDD350FDEFF52795525B7",
			wantPub:  "0330E7FC9D56BB25D6893BA3F317AE5BCF33B3291BD63DB32654A313222F7FD020",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
