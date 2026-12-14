package wallet

import (
	"encoding/hex"
	"strings"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWalletFromSeed(t *testing.T) {
	testCases := []struct {
		Seed           string
		PublicKey      string
		PrivateKey     string
		ClassicAddress types.Address
		MasterAddress  types.Address
	}{
		{
			Seed:           "sEd7io6yt5dFJrcePgRiFVHvmkJhJD1",
			PublicKey:      "EDC9DA1AA7513D891B58B3C9BEBAE3EB12620AFF4ABBA806B23BB3FA62109CE87F",
			PrivateKey:     "EDE01A1644C9FDE0367A7A285CA69798066C131C1133E1128B170CA65AEA5C6D19",
			ClassicAddress: "rn5M6BQCmQAzBxms9A84qEpx1Fdn9y7jdD",
		},
		{
			Seed:           "sEdTLE1G6QVc8znymeRZD3s5oajQcY5",
			PublicKey:      "ED676AD70576E126B46F6AF52D908FAB8F352F3A0BA05F48613DF017F6B83205B6",
			PrivateKey:     "ED31053AC2D97A74EA3A401CF23EEDA20400500CCFB82F442A8E0E6096A4150A9F",
			ClassicAddress: "r9D79PwpT5Z5xztgiQQgmxcYbF249PefnW",
		},
		{
			Seed:           "sEd71D6u2LkA36TMfJ5rApVsgZXQE9F",
			PublicKey:      "ED0A8A14F3226B2109047662605898F96F61764A9269B7823453A04A7B4F524C0E",
			PrivateKey:     "ED2C0EAB27E1411DBB8FACC88D531A69967DA0E45AC7821A4041A5AEE24BB8FF29",
			ClassicAddress: "rs7cvHcsEF54DEs2y24Tpph3Xf71xUUrFu",
		},
		{
			Seed:          "sh8i92YRnEjJy3fpFkL8txQSCVo79",
			PublicKey:     "03AEEFE1E8ED4BBC009DE996AC03A8C6B5713B1554794056C66E5B8D1753C7DD0E",
			PrivateKey:    "004265A28F3E18340A490421D47B2EB8DBC2C0BF2C24CEFEA971B61CED2CABD233",
			MasterAddress: "rUAi7pipxGpYfPNg3LtPcf2ApiS8aw9A93",
		},
	}

	for _, tc := range testCases {
		wallet, err := FromSeed(tc.Seed, tc.MasterAddress.String())
		if err != nil {
			t.Errorf("Error generating wallet from seed: %s", err)
		}

		if wallet.PublicKey != tc.PublicKey {
			t.Errorf("Public key does not match expected value. Expected: %s, got: %s", tc.PublicKey, wallet.PublicKey)
		}

		if wallet.PrivateKey != tc.PrivateKey {
			t.Errorf("Private key does not match expected value. Expected: %s, got: %s", tc.PrivateKey, wallet.PrivateKey)
		}

		if tc.MasterAddress != "" {
			if wallet.ClassicAddress != tc.MasterAddress {
				t.Errorf("Classic address does not match expected value. Expected: %s, got: %s", tc.MasterAddress, wallet.ClassicAddress)
			}
		} else {
			if wallet.ClassicAddress != tc.ClassicAddress {
				t.Errorf("Classic address does not match expected value. Expected: %s, got: %s", tc.ClassicAddress, wallet.ClassicAddress)
			}
		}
	}
}

func TestNewWalletFromSecret(t *testing.T) {
	testCases := []struct {
		Seed           string
		PublicKey      string
		PrivateKey     string
		ClassicAddress types.Address
	}{
		{
			Seed:           "sEd7io6yt5dFJrcePgRiFVHvmkJhJD1",
			PublicKey:      "EDC9DA1AA7513D891B58B3C9BEBAE3EB12620AFF4ABBA806B23BB3FA62109CE87F",
			PrivateKey:     "EDE01A1644C9FDE0367A7A285CA69798066C131C1133E1128B170CA65AEA5C6D19",
			ClassicAddress: "rn5M6BQCmQAzBxms9A84qEpx1Fdn9y7jdD",
		},
		{
			Seed:           "sEdTLE1G6QVc8znymeRZD3s5oajQcY5",
			PublicKey:      "ED676AD70576E126B46F6AF52D908FAB8F352F3A0BA05F48613DF017F6B83205B6",
			PrivateKey:     "ED31053AC2D97A74EA3A401CF23EEDA20400500CCFB82F442A8E0E6096A4150A9F",
			ClassicAddress: "r9D79PwpT5Z5xztgiQQgmxcYbF249PefnW",
		},
		{
			Seed:           "sEd71D6u2LkA36TMfJ5rApVsgZXQE9F",
			PublicKey:      "ED0A8A14F3226B2109047662605898F96F61764A9269B7823453A04A7B4F524C0E",
			PrivateKey:     "ED2C0EAB27E1411DBB8FACC88D531A69967DA0E45AC7821A4041A5AEE24BB8FF29",
			ClassicAddress: "rs7cvHcsEF54DEs2y24Tpph3Xf71xUUrFu",
		},
	}

	for _, tc := range testCases {
		wallet, err := FromSecret(tc.Seed)
		if err != nil {
			t.Errorf("Error generating wallet from seed: %s", err)
		}

		if wallet.PublicKey != tc.PublicKey {
			t.Errorf("Public key does not match expected value. Expected: %s, got: %s", tc.PublicKey, wallet.PublicKey)
		}

		if wallet.PrivateKey != tc.PrivateKey {
			t.Errorf("Private key does not match expected value. Expected: %s, got: %s", tc.PrivateKey, wallet.PrivateKey)
		}

		if wallet.ClassicAddress != tc.ClassicAddress {
			t.Errorf("Classic address does not match expected value. Expected: %s, got: %s", tc.ClassicAddress, wallet.ClassicAddress)
		}
	}
}

func TestDecodeUntaggedAccount(t *testing.T) {
	t.Run("valid addresses", func(t *testing.T) {
		testCases := []struct {
			name     string
			input    string
			expected string
		}{
			{
				name:     "classic address unchanged",
				input:    "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				expected: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
			},
			{
				name:     "untagged X-address converted to classic",
				input:    "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ",
				expected: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				gotMaster, err := resolveClassicAddress("", tc.input)
				require.NoError(t, err)
				assert.Equal(t, types.Address(tc.expected), gotMaster)

				gotSigner, err := decodeSignerAddress(tc.input)
				require.NoError(t, err)
				assert.Equal(t, tc.expected, gotSigner.Classic)
			})
		}

		t.Run("empty masterAddress derives from public key", func(t *testing.T) {
			const pubKey = "030E58CDD076E798C84755590AAF6237CA8FAE821070A59F648B517A30DC6F589D"
			expected, err := keypairs.DeriveClassicAddress(pubKey)
			require.NoError(t, err)

			got, err := resolveClassicAddress(pubKey, "")
			require.NoError(t, err)
			assert.Equal(t, types.Address(expected), got)
		})
	})

	t.Run("rejected addresses", func(t *testing.T) {
		testCases := []struct {
			name       string
			input      string
			masterErrs []error
			signerErrs []error
		}{
			{
				name:       "X-address with explicit zero tag",
				input:      "XV5sbjUmgPpvXv4ixFWZ5ptAYZ6PD2m4Er6SnvjVLpMWPjR",
				masterErrs: []error{ErrInvalidMasterAddress, ErrAddressHasTag},
				signerErrs: []error{xrpl.ErrInvalidSigner, ErrAddressHasTag},
			},
			{
				name:       "X-address with non-zero tag",
				input:      "X7AcgcsBL6XDcUb289X4mJ8djcdyKaGZMhc9YTE92ehJ2Fu",
				masterErrs: []error{ErrInvalidMasterAddress, ErrAddressHasTag},
				signerErrs: []error{xrpl.ErrInvalidSigner, ErrAddressHasTag},
			},
			{
				name:       "invalid address string",
				input:      "not-a-valid-address",
				masterErrs: []error{ErrInvalidMasterAddress, addresscodec.ErrInvalidAddressFormat},
				signerErrs: []error{xrpl.ErrInvalidSigner, addresscodec.ErrInvalidAddressFormat},
			},
			{
				name:       "corrupted X-address checksum",
				input:      "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqX",
				masterErrs: []error{ErrInvalidMasterAddress, addresscodec.ErrInvalidAddressFormat},
				signerErrs: []error{xrpl.ErrInvalidSigner, addresscodec.ErrInvalidAddressFormat},
			},
			{
				name:       "zero account ID",
				input:      "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
				masterErrs: []error{ErrMasterAddressZero, ErrInvalidMasterAddress, transaction.ErrZeroAccountID},
				signerErrs: []error{transaction.ErrSignerAccountZero, transaction.ErrZeroAccountID},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				gotMaster, err := resolveClassicAddress("", tc.input)
				require.Error(t, err)
				for _, wantErr := range tc.masterErrs {
					require.ErrorIs(t, err, wantErr)
				}
				assert.Empty(t, gotMaster)

				gotSigner, err := decodeSignerAddress(tc.input)
				require.Error(t, err)
				for _, wantErr := range tc.signerErrs {
					require.ErrorIs(t, err, wantErr)
				}
				assert.Equal(t, addresscodec.DecodedAddress{}, gotSigner)

				gotBare, err := decodeUntaggedAccount(tc.input, nil, transaction.ErrAccountZero)
				require.Error(t, err)
				assert.NotContains(t, err.Error(), "%!")
				assert.Equal(t, addresscodec.DecodedAddress{}, gotBare)
			})
		}
	})
}

func TestGetXAddress(t *testing.T) {
	// Pinned vectors from xrpl.js Wallet X-address tests.
	pubKey := "030E58CDD076E798C84755590AAF6237CA8FAE821070A59F648B517A30DC6F589D"
	classicAddr, err := keypairs.DeriveClassicAddress(pubKey)
	require.NoError(t, err)

	w := &Wallet{
		PublicKey:      pubKey,
		ClassicAddress: types.Address(classicAddr),
	}

	tag1337 := uint32(1337)
	tagZero := uint32(0)

	t.Run("pinned xrpl.js vectors", func(t *testing.T) {
		testCases := []struct {
			name      string
			tag       *uint32
			isTestnet bool
			expected  string
		}{
			{
				name:      "Mainnet with tag 1337",
				tag:       &tag1337,
				isTestnet: false,
				expected:  "X7gJ5YK8abHf2eTPWPFHAAot8Knck11QGqmQ7a6a3Z8PJvk",
			},
			{
				name:      "Testnet with tag 1337",
				tag:       &tag1337,
				isTestnet: true,
				expected:  "T7bq3e7kxYq9pwDz8UZhqAZoEkcRGTXSNr5immvcj3DYRaV",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				xAddr, err := w.GetXAddress(tc.tag, tc.isTestnet)
				require.NoError(t, err)
				assert.Equal(t, tc.expected, xAddr)
			})
		}
	})

	t.Run("round-trip tag and network flags", func(t *testing.T) {
		testCases := []struct {
			name       string
			tag        *uint32
			isTestnet  bool
			wantHasTag bool
			wantTag    uint32
		}{
			{name: "Mainnet without tag", tag: nil, isTestnet: false, wantHasTag: false},
			{name: "Testnet without tag", tag: nil, isTestnet: true, wantHasTag: false},
			{name: "Mainnet with explicit zero tag", tag: &tagZero, isTestnet: false, wantHasTag: true, wantTag: 0},
			{name: "Mainnet with tag 1337", tag: &tag1337, isTestnet: false, wantHasTag: true, wantTag: 1337},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				xAddr, err := w.GetXAddress(tc.tag, tc.isTestnet)
				require.NoError(t, err)

				gotClassic, gotTag, gotHasTag, gotTestnet, err := addresscodec.XAddressToClassicAddress(xAddr)
				require.NoError(t, err)
				assert.Equal(t, w.ClassicAddress.String(), gotClassic)
				assert.Equal(t, tc.wantHasTag, gotHasTag)
				assert.Equal(t, tc.wantTag, gotTag)
				assert.Equal(t, tc.isTestnet, gotTestnet)
			})
		}
	})

	t.Run("invalid classic address", func(t *testing.T) {
		badWallet := &Wallet{ClassicAddress: "invalid"}
		xAddr, err := badWallet.GetXAddress(nil, false)
		require.ErrorIs(t, err, addresscodec.ErrInvalidClassicAddress)
		assert.Empty(t, xAddr)
	})
}

func TestFromEntropy(t *testing.T) {
	zeroEntropy := make([]byte, 16)
	seqEntropy, err := hex.DecodeString("0123456789ABCDEF0123456789ABCDEF")
	require.NoError(t, err)

	zeroEdWallet := Wallet{
		PublicKey:      "ED1A7C082846CFF58FF9A892BA4BA2593151CCF1DBA59F37714CC9ED39824AF85F",
		PrivateKey:     "ED0B6CBAC838DFE7F47EA1BD0DF00EC282FDF45510C92161072CCFB84035390C4D",
		ClassicAddress: "r9zRhGr7b6xPekLvT6wP4qNdWMryaumZS7",
		Seed:           "sEdSJHS4oiAdz7w2X2ni1gFiqtbJHqE",
	}

	// Pinned vectors from xrpl.js Wallet and secret-numbers tests.
	t.Run("deterministic derivation", func(t *testing.T) {
		testCases := []struct {
			name     string
			entropy  []byte
			opts     *EntropyOptions
			expected Wallet
		}{
			{
				name:     "zero entropy with nil opts defaults to ed25519",
				entropy:  zeroEntropy,
				opts:     nil,
				expected: zeroEdWallet,
			},
			{
				name:     "zero entropy with explicit ed25519",
				entropy:  zeroEntropy,
				opts:     &EntropyOptions{Algorithm: crypto.ED25519()},
				expected: zeroEdWallet,
			},
			{
				name:    "zero entropy with explicit secp256k1",
				entropy: zeroEntropy,
				opts:    &EntropyOptions{Algorithm: crypto.SECP256K1()},
				expected: Wallet{
					PublicKey:      "0390A196799EE412284A5D80BF78C3E84CBB80E1437A0AECD9ADF94D7FEAAFA284",
					PrivateKey:     "002512BBDFDBB77510883B7DCCBEF270B86DEAC8B64AC762873D75A1BEE6298665",
					ClassicAddress: "rGCkuB7PBr5tNy68tPEABEtcdno4hE6Y7f",
					Seed:           "sp6JS7f14BuwFY8Mw6bTtLKWauoUs",
				},
			},
			{
				name:    "sequential entropy ed25519",
				entropy: seqEntropy,
				opts:    &EntropyOptions{Algorithm: crypto.ED25519()},
				expected: Wallet{
					PublicKey:      "ED8D22673843C397DB7A0615682262CDDB259A4739CBA3B8D752A20450C9230708",
					PrivateKey:     "EDB40AEB46A4561B14803082EC451620844EF0A875745C81A93E3919F49C2F903D",
					ClassicAddress: "rMjDw1h3vQZUfYkQJV7PXeToajAA4JtkFJ",
					Seed:           "sEdSKUm3MuTvN745ezpSM94Xw45BsbA",
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				w, err := FromEntropy(tc.entropy, tc.opts)
				require.NoError(t, err)
				assert.Equal(t, tc.expected, w)
			})
		}
	})

	t.Run("MasterAddress override and error wiring", func(t *testing.T) {
		regularWallet := zeroEdWallet
		regularWallet.ClassicAddress = "rUAi7pipxGpYfPNg3LtPcf2ApiS8aw9A93"

		w, err := FromEntropy(zeroEntropy, &EntropyOptions{MasterAddress: "rUAi7pipxGpYfPNg3LtPcf2ApiS8aw9A93"})
		require.NoError(t, err)
		assert.Equal(t, regularWallet, w)

		xAddrWallet := zeroEdWallet
		xAddrWallet.ClassicAddress = "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59"

		w, err = FromEntropy(zeroEntropy, &EntropyOptions{MasterAddress: "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ"})
		require.NoError(t, err)
		assert.Equal(t, xAddrWallet, w)

		w, err = FromEntropy(zeroEntropy, &EntropyOptions{MasterAddress: "XV5sbjUmgPpvXv4ixFWZ5ptAYZ6PD2m4Er6SnvjVLpMWPjR"})
		require.ErrorIs(t, err, ErrAddressHasTag)
		assert.Equal(t, Wallet{}, w)
	})

	t.Run("invalid entropy lengths", func(t *testing.T) {
		testCases := []struct {
			name    string
			entropy []byte
		}{
			{name: "nil entropy", entropy: nil},
			{name: "empty entropy", entropy: []byte{}},
			{name: "15-byte entropy", entropy: make([]byte, 15)},
			{name: "17-byte entropy", entropy: make([]byte, 17)},
			{name: "32-byte entropy", entropy: make([]byte, 32)},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				w, err := FromEntropy(tc.entropy, nil)
				require.ErrorIs(t, err, keypairs.ErrInvalidEntropyLength)
				assert.Equal(t, Wallet{}, w)
			})
		}
	})
}

func TestIsValidSecret(t *testing.T) {
	testCases := []struct {
		name   string
		secret string
		want   bool
	}{
		{name: "valid ed25519 seed", secret: "sEd7io6yt5dFJrcePgRiFVHvmkJhJD1", want: true},
		{name: "valid secp256k1 seed", secret: "snVB4iTWYqsWZaj1hkvAy1QzqNbAg", want: true},
		{name: "valid secp256k1 genesis seed", secret: "snoPBrXtMeMyMHUVTgbuqAfg1SUTb", want: true},
		{name: "empty string", secret: "", want: false},
		{name: "classic address", secret: "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", want: false},
		{name: "corrupted checksum", secret: "snVB4iTWYqsWZaj1hkvAy1QzqNbAh", want: false},
		{name: "whitespace around valid seed", secret: " snVB4iTWYqsWZaj1hkvAy1QzqNbAg", want: false},
		{name: "BIP39 mnemonic", secret: "assault rare scout seed design extend noble drink talk control guitar quote", want: false},
		{name: "hex private key", secret: "00B6FE8507D977E46E988A8A94DB3B8B35E404B60F8B11AC5213FA8B5ABC8A8D19", want: false},
		{name: "overlong input", secret: strings.Repeat("s", 200), want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsValidSecret(tc.secret))
		})
	}
}
