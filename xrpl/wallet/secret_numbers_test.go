package wallet

import (
	"regexp"
	"testing"

	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFromSecretNumbers(t *testing.T) {
	t.Parallel()

	const (
		xrplJSSecretNumbers = "399150 474506 009147 088773 432160 282843 253738 605430"
		apiVector1          = "002913 177673 352434 527196 002910 177672 352435 527190"
		apiVector2          = "084677 005323 580272 282388 626800 105300 560913 071783"
	)

	xrplJSSecpWallet := Wallet{
		PublicKey:      "03BFC2F7AE242C3493187FA0B72BE97B2DF71194FB772E507FF9DEA0AD13CA1625",
		PrivateKey:     "00B6FE8507D977E46E988A8A94DB3B8B35E404B60F8B11AC5213FA8B5ABC8A8D19",
		ClassicAddress: "rQKQsPeE3iTRyfUypLhuq74gZdcRdwWqDp",
		Seed:           "sh1HiK7SwjS1VxFdXi7qeMHRedrYX",
	}
	xrplJSEdWallet := Wallet{
		PublicKey:      "ED8079E575450E256C496578480020A33E19B579D58A2DB8FF13FC6B05B9229DE3",
		PrivateKey:     "EDD2AF6288A903DED9860FC62E778600A985BDF804E40BD8266505553E3222C3DA",
		ClassicAddress: "rHnnXF4oYodLonx7P7MV4WaqPUvBWzskEw",
		Seed:           "sEd77GiNwRkBYwqzZiTrmh21oovzSAC",
	}
	vector2SecpWallet := Wallet{
		PublicKey:      "020526A0EDC9123F7FBB7588402518B80FCD2C8D8AB4C45F5A68A2F220098EA06F",
		PrivateKey:     "005122B2127B4635FEE7D242FA6EC9B02B611C04494D0D7D49764374D90C8BC8D3",
		ClassicAddress: "rfqJsRLLmr7wdWnEzW1mP6AVaPSdzmso9Z",
		Seed:           "sswpWwri7Y11dNCSmXdphgcoPZk3y",
	}

	t.Run("algorithm vectors and seed round-trip", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name     string
			input    string
			opts     *SecretNumbersOptions
			expected Wallet
		}{
			{
				name:     "xrpl.js vector default algorithm (secp256k1)",
				input:    xrplJSSecretNumbers,
				opts:     nil,
				expected: xrplJSSecpWallet,
			},
			{
				name:     "xrpl.js vector explicit secp256k1",
				input:    xrplJSSecretNumbers,
				opts:     &SecretNumbersOptions{Algorithm: crypto.SECP256K1()},
				expected: xrplJSSecpWallet,
			},
			{
				name:     "xrpl.js vector explicit ed25519",
				input:    xrplJSSecretNumbers,
				opts:     &SecretNumbersOptions{Algorithm: crypto.ED25519()},
				expected: xrplJSEdWallet,
			},
			{
				name:  "secret-numbers entropy vector ed25519",
				input: apiVector1,
				opts:  &SecretNumbersOptions{Algorithm: crypto.ED25519()},
				expected: Wallet{
					PublicKey:      "ED8D22673843C397DB7A0615682262CDDB259A4739CBA3B8D752A20450C9230708",
					PrivateKey:     "EDB40AEB46A4561B14803082EC451620844EF0A875745C81A93E3919F49C2F903D",
					ClassicAddress: "rMjDw1h3vQZUfYkQJV7PXeToajAA4JtkFJ",
					Seed:           "sEdSKUm3MuTvN745ezpSM94Xw45BsbA",
				},
			},
			{
				name:  "secret-numbers vector 2 ed25519",
				input: apiVector2,
				opts:  &SecretNumbersOptions{Algorithm: crypto.ED25519()},
				expected: Wallet{
					PublicKey:      "EDBB1A131EA944C5D07D1DE39CAD2E128329CD1321F2F5759D2BB3EB94D5B8AB2F",
					PrivateKey:     "EDB55E7518A732963CD444E6D1E682DCD6AD60DD53AA5743854D4C4AB52E2D6800",
					ClassicAddress: "rJmyR83BfJdRpJabbkBH2ES8mkR168bNVJ",
					Seed:           "sEdSmrWh6iszywyGQCgguErD9DiuBY8",
				},
			},
			{
				name:     "secret-numbers vector 2 secp256k1",
				input:    apiVector2,
				opts:     &SecretNumbersOptions{Algorithm: crypto.SECP256K1()},
				expected: vector2SecpWallet,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				w, err := FromSecretNumbers(tc.input, tc.opts)
				require.NoError(t, err)
				assert.Equal(t, tc.expected, w)

				fromSeed, err := FromSeed(w.Seed, "")
				require.NoError(t, err)
				assert.Equal(t, w, fromSeed)
			})
		}
	})

	t.Run("input format variants match canonical spelling", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name     string
			input    string
			expected Wallet
		}{
			{
				name:     "contiguous 48 digits without separators",
				input:    "084677005323580272282388626800105300560913071783",
				expected: vector2SecpWallet,
			},
			{
				name: "multiline with leading and trailing whitespace",
				input: `
					084677 005323
					580272 282388
					626800 105300
					560913 071783
				`,
				expected: vector2SecpWallet,
			},
			{
				name:     "hyphen-delimited blocks",
				input:    "084677-005323-580272-282388-626800-105300-560913-071783",
				expected: vector2SecpWallet,
			},
			{
				name:     "XLS-12 lettered blocks A.-H.",
				input:    "A. 399150\nB. 474506\nC. 009147\nD. 088773\nE. 432160\nF. 282843\nG. 253738\nH. 605430",
				expected: xrplJSSecpWallet,
			},
			{
				name:     "xrplsn QR URI format",
				input:    "xrplsn:399150-474506-009147-088773-432160-282843-253738-605430",
				expected: xrplJSSecpWallet,
			},
			{
				name:     "comma-separated blocks",
				input:    "399150,474506,009147,088773,432160,282843,253738,605430",
				expected: xrplJSSecpWallet,
			},
			{
				name:     "NBSP-separated blocks",
				input:    "399150\u00a0474506\u00a0009147\u00a0088773\u00a0432160\u00a0282843\u00a0253738\u00a0605430",
				expected: xrplJSSecpWallet,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				w, err := FromSecretNumbers(tc.input, nil)
				require.NoError(t, err)
				assert.Equal(t, tc.expected, w)
			})
		}
	})

	t.Run("MasterAddress overrides", func(t *testing.T) {
		t.Parallel()

		regularWallet := xrplJSSecpWallet
		regularWallet.ClassicAddress = "rUAi7pipxGpYfPNg3LtPcf2ApiS8aw9A93"

		w, err := FromSecretNumbers(xrplJSSecretNumbers, &SecretNumbersOptions{MasterAddress: "rUAi7pipxGpYfPNg3LtPcf2ApiS8aw9A93"})
		require.NoError(t, err)
		assert.Equal(t, regularWallet, w)

		xAddrWallet := xrplJSSecpWallet
		xAddrWallet.ClassicAddress = "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59"

		w, err = FromSecretNumbers(xrplJSSecretNumbers, &SecretNumbersOptions{MasterAddress: "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ"})
		require.NoError(t, err)
		assert.Equal(t, xAddrWallet, w)
	})

	t.Run("FromSecretNumberBlocks", func(t *testing.T) {
		t.Parallel()

		xrplJSSlice := []string{
			"399150", "474506", "009147", "088773",
			"432160", "282843", "253738", "605430",
		}

		testCases := []struct {
			name     string
			opts     *SecretNumbersOptions
			expected Wallet
		}{
			{
				name:     "default secp256k1",
				opts:     nil,
				expected: xrplJSSecpWallet,
			},
			{
				name:     "explicit ed25519",
				opts:     &SecretNumbersOptions{Algorithm: crypto.ED25519()},
				expected: xrplJSEdWallet,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				w, err := FromSecretNumberBlocks(xrplJSSlice, tc.opts)
				require.NoError(t, err)
				assert.Equal(t, tc.expected, w)
			})
		}
	})
}

func TestFromSecretNumbersErrors(t *testing.T) {
	t.Parallel()

	digitChunkRe := regexp.MustCompile(`\d{5,}`)

	assertNoSecretDigitsLeaked := func(t *testing.T, input string, err error) {
		t.Helper()
		for _, chunk := range digitChunkRe.FindAllString(input, -1) {
			assert.NotContains(t, err.Error(), chunk, "error message must not echo secret digits")
			assert.NotContains(t, err.Error(), chunk[:5], "error message must not echo secret payload")
		}
	}

	t.Run("string errors", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name        string
			input       string
			opts        *SecretNumbersOptions
			expectedErr error
		}{
			{
				name:        "empty string",
				input:       "",
				expectedErr: ErrInvalidSecretNumbers,
			},
			{
				name:        "too few blocks",
				input:       "084677 005323 580272 282388 626800 105300 560913",
				expectedErr: ErrInvalidSecretNumbers,
			},
			{
				name:        "too many blocks",
				input:       "084677 005323 580272 282388 626800 105300 560913 071783 000000",
				expectedErr: ErrInvalidSecretNumbers,
			},
			{
				name:        "block shorter than 6 digits",
				input:       "08467 005323 580272 282388 626800 105300 560913 071783",
				expectedErr: ErrInvalidSecretNumbers,
			},
			{
				name:        "non-digit replaces a digit leaving 47 digits",
				input:       "08467a 005323 580272 282388 626800 105300 560913 071783",
				expectedErr: ErrInvalidSecretNumbers,
			},
			{
				name:        "checksum mismatch (xrpl.js api.test.ts)",
				input:       "084677 005324 580272 626800 282388 105300 560913 071783",
				expectedErr: ErrInvalidSecretNumbersChecksum,
			},
			{
				name:        "checksum digit 9 is impossible mod 9",
				input:       "000009 000000 000000 000000 000000 000000 000000 000000",
				expectedErr: ErrInvalidSecretNumbersChecksum,
			},
			{
				name:        "5-digit value exceeds uint16 max (65536)",
				input:       "655367 005323 580272 282388 626800 105300 560913 071783",
				expectedErr: ErrInvalidSecretNumbers,
			},
			{
				name:        "tagged X-address masterAddress error wiring",
				input:       "399150 474506 009147 088773 432160 282843 253738 605430",
				opts:        &SecretNumbersOptions{MasterAddress: "XV5sbjUmgPpvXv4ixFWZ5ptAYZ6PD2m4Er6SnvjVLpMWPjR"},
				expectedErr: ErrAddressHasTag,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				w, err := FromSecretNumbers(tc.input, tc.opts)
				require.ErrorIs(t, err, tc.expectedErr)
				assertNoSecretDigitsLeaked(t, tc.input, err)
				assert.Equal(t, Wallet{}, w)
			})
		}
	})

	t.Run("block slice errors", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name        string
			blocks      []string
			expectedErr error
		}{
			{
				name:        "too few blocks",
				blocks:      []string{"084677", "005323"},
				expectedErr: ErrInvalidSecretNumbers,
			},
			{
				name: "non-digit in payload",
				blocks: []string{
					"08467a", "005323", "580272", "282388",
					"626800", "105300", "560913", "071783",
				},
				expectedErr: ErrInvalidSecretNumbers,
			},
			{
				name: "spaces inside element",
				blocks: []string{
					"084677 005323", "580272", "282388", "626800",
					"105300", "560913", "071783", "000000",
				},
				expectedErr: ErrInvalidSecretNumbers,
			},
			{
				name: "uint16 overflow in block",
				blocks: []string{
					"655367", "005323", "580272", "282388",
					"626800", "105300", "560913", "071783",
				},
				expectedErr: ErrInvalidSecretNumbers,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				w, err := FromSecretNumberBlocks(tc.blocks, nil)
				require.ErrorIs(t, err, tc.expectedErr)
				for _, b := range tc.blocks {
					assertNoSecretDigitsLeaked(t, b, err)
				}
				assert.Equal(t, Wallet{}, w)
			})
		}
	})
}
