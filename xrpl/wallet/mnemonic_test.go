package wallet

import (
	"slices"
	"strings"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/bsv-blockchain/go-sdk/compat/bip39"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWalletFromMnemonic(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		mnemonic       string
		publicKey      string
		privateKey     string
		classicAddress types.Address
	}{
		{
			name:           "canonical",
			mnemonic:       "midnight help already frost arena force omit physical please dwarf envelope royal dice surge eight often muscle tired blast begin waste fat rescue debate",
			publicKey:      "028E831F16FD85ABEDA7577B6F4F26500FAB80AEA54B8A89EEC6FA44BCC7AF5678",
			privateKey:     "00C503FC86436D384F37F946E8DE3B8D9B4D09961424B7ABEF47DEE229A499D557",
			classicAddress: "rpa9S5fRbS2ZAf2cdFGtezhGYgom1iD4yh",
		},
		{
			name:           "no-break spaces",
			mnemonic:       strings.ReplaceAll("midnight help already frost arena force omit physical please dwarf envelope royal dice surge eight often muscle tired blast begin waste fat rescue debate", " ", "\u00a0"),
			publicKey:      "028E831F16FD85ABEDA7577B6F4F26500FAB80AEA54B8A89EEC6FA44BCC7AF5678",
			privateKey:     "00C503FC86436D384F37F946E8DE3B8D9B4D09961424B7ABEF47DEE229A499D557",
			classicAddress: "rpa9S5fRbS2ZAf2cdFGtezhGYgom1iD4yh",
		},
		{
			name:           "ideographic spaces",
			mnemonic:       strings.ReplaceAll("midnight help already frost arena force omit physical please dwarf envelope royal dice surge eight often muscle tired blast begin waste fat rescue debate", " ", "\u3000"),
			publicKey:      "028E831F16FD85ABEDA7577B6F4F26500FAB80AEA54B8A89EEC6FA44BCC7AF5678",
			privateKey:     "00C503FC86436D384F37F946E8DE3B8D9B4D09961424B7ABEF47DEE229A499D557",
			classicAddress: "rpa9S5fRbS2ZAf2cdFGtezhGYgom1iD4yh",
		},
		{
			name:           "en spaces",
			mnemonic:       strings.ReplaceAll("midnight help already frost arena force omit physical please dwarf envelope royal dice surge eight often muscle tired blast begin waste fat rescue debate", " ", "\u2002"),
			publicKey:      "028E831F16FD85ABEDA7577B6F4F26500FAB80AEA54B8A89EEC6FA44BCC7AF5678",
			privateKey:     "00C503FC86436D384F37F946E8DE3B8D9B4D09961424B7ABEF47DEE229A499D557",
			classicAddress: "rpa9S5fRbS2ZAf2cdFGtezhGYgom1iD4yh",
		},
		{
			name:           "24-word vector 2",
			mnemonic:       "honey tip lunch empower omit invite nuclear tent brother sadness still exercise odor harbor alcohol huge wait swamp vessel tired swallow supreme silk spawn",
			publicKey:      "038D4EA460687B0FF43E95D9CB56E439AC2C65D890C9FD8B553FF24997C5F91D9A",
			privateKey:     "00C2C6F996F5FAD5168CAAAD6E58E518641A41E8E164A6FADC540F52D728E2A4AB",
			classicAddress: "rPdkbYi6ok7HFpbRo6CSxeDUg951tVdA1m",
		},
		{
			name:           "24-word vector 3",
			mnemonic:       "hen toe quarter robust elevator badge coconut all place desk pen school topic life seminar run salute paddle hurdle impact push amount oblige citizen",
			publicKey:      "0388AE366DF0D8819760B82319C7A04CA06CC1D49EB5D41ED8DA0C8903DE8FF812",
			privateKey:     "001CBDDCA87FB57FB5A9D96ECE29D5710DA8421891F40CFA2262120DBB61E5050D",
			classicAddress: "rsKbuMTkzR5HU96j8pdGsSuzmZEiZ6mKh5",
		},
		{
			name:           "xrpl.js 12-word vector",
			mnemonic:       "assault rare scout seed design extend noble drink talk control guitar quote",
			publicKey:      "035953FCD81D001CF634EB44A87940F3F98ADF2483D09C914BAED0539BE50F385D",
			privateKey:     "0013FC461CA5799F1357C8130AF703CBA7E9C28E072C6CA8F7DEF8601CDE98F394",
			classicAddress: "rJUr92pXcNtH6PtFfbRhHCo469XmPrbTJU",
		},
		{
			name:           "full-width letters",
			mnemonic:       "ａｓｓａｕｌｔ rare scout seed design extend noble drink talk control guitar quote",
			publicKey:      "035953FCD81D001CF634EB44A87940F3F98ADF2483D09C914BAED0539BE50F385D",
			privateKey:     "0013FC461CA5799F1357C8130AF703CBA7E9C28E072C6CA8F7DEF8601CDE98F394",
			classicAddress: "rJUr92pXcNtH6PtFfbRhHCo469XmPrbTJU",
		},
		{
			name:           "leading-zero intermediate key at m/44'",
			mnemonic:       "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon cool",
			publicKey:      "02138ECD5573CA238C39A927F9F7333C49F1CAB3BA990DFDDDCF8592E62C67433E",
			privateKey:     "00AA9D0ABF5265C9576A947564DA6863FECF1AD19A6F706399D0295C122E906C1F",
			classicAddress: "rDXkBtV9t8ZDsd2WiKiZVmVrXEyuUcbMkr",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			wallet, err := FromMnemonic(tc.mnemonic, nil)
			require.NoError(t, err)
			require.Equal(t, tc.publicKey, wallet.PublicKey)
			require.Equal(t, tc.privateKey, wallet.PrivateKey)
			require.Equal(t, tc.classicAddress, wallet.ClassicAddress)
		})
	}
}

func TestFromMnemonicNonCanonicalWhitespace(t *testing.T) {
	t.Parallel()

	const mnemonic = "midnight help already frost arena force omit physical please dwarf envelope royal dice surge eight often muscle tired blast begin waste fat rescue debate"

	testCases := []struct {
		name     string
		mnemonic string
	}{
		{name: "trailing newline", mnemonic: mnemonic + "\n"},
		{name: "double space", mnemonic: "midnight  " + mnemonic[len("midnight "):]},
		{name: "tab", mnemonic: "midnight\t" + mnemonic[len("midnight "):]},
		{name: "leading space", mnemonic: " " + mnemonic},
		{name: "trailing space", mnemonic: mnemonic + " "},
		{name: "ogham space mark", mnemonic: "midnight\u1680" + mnemonic[len("midnight "):]},
		{name: "next line", mnemonic: "midnight\u0085" + mnemonic[len("midnight "):]},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			wallet, err := FromMnemonic(tc.mnemonic, nil)
			require.ErrorIs(t, err, ErrNonCanonicalMnemonic)
			require.ErrorIs(t, err, bip39.ErrInvalidMnemonic)
			require.Equal(t, Wallet{}, wallet)
		})
	}
}

func TestFromMnemonicLegacy(t *testing.T) {
	const mnemonic = "midnight help already frost arena force omit physical please dwarf envelope royal dice surge eight often muscle tired blast begin waste fat rescue debate"

	// Keep the top-level test non-parallel so the custom-wordlist subtest below
	// never mutates bip39's global wordlist concurrently with parallel tests.
	t.Run("vectors", func(t *testing.T) {
		testCases := []struct {
			name           string
			mnemonic       string
			classicAddress types.Address
			privateKey     string
		}{
			{name: "canonical", mnemonic: mnemonic, classicAddress: "rpa9S5fRbS2ZAf2cdFGtezhGYgom1iD4yh", privateKey: "00C503FC86436D384F37F946E8DE3B8D9B4D09961424B7ABEF47DEE229A499D557"},
			{name: "trailing newline", mnemonic: mnemonic + "\n", classicAddress: "r3a3m8U8huGvkCUG99hxNak5nVpsn85Qto", privateKey: "0037AA4A01917A8CF0D10C0ACB0B7B1BE2A23D122236F17C7A8E9925B00B9B78FC"},
			{name: "double space", mnemonic: "midnight  " + mnemonic[len("midnight "):], classicAddress: "rsdSCQE6dZjYCEFDJiATVdrsi3WdDBpQG1", privateKey: "00D1D00BA1638C95E84107FEACDFC80913675E33064AE33437D70F38246BC7A89E"},
			{name: "tab", mnemonic: "midnight\t" + mnemonic[len("midnight "):], classicAddress: "rPvF4c1rQEGTZGNt4efQDXP9s22j8pgQVT", privateKey: "00C644DB0E1ECEA3AD16A7CD45A918A58A4AA825F12E6828569CDA78FF919D5361"},
			{name: "no-break spaces", mnemonic: strings.ReplaceAll(mnemonic, " ", "\u00a0"), classicAddress: "rKqSYdnPTaahcj8gdQERU7jAkmmDWHRzcj", privateKey: "0020EA403FEA685437C1ED53773AA00CCF42485FC15FA2E98C7A49AD9877000C13"},
			{name: "leading-zero intermediate key at m/44'", mnemonic: "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon cool", classicAddress: "rE9aZSewjccTJL5oJAMfovnF2y4Fmch2E2", privateKey: "006A08C214A9411FDF4CE738CF7EB0F4CFD8CC7AD10FC1C7EF6664701E408A4316"},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				wallet, err := FromMnemonicLegacy(tc.mnemonic)
				require.NoError(t, err)
				require.Equal(t, tc.classicAddress, wallet.ClassicAddress)
				require.Equal(t, tc.privateKey, wallet.PrivateKey)
			})
		}

		t.Run("full-width letters rejected", func(t *testing.T) {
			t.Parallel()

			wallet, err := FromMnemonicLegacy("ａｓｓａｕｌｔ rare scout seed design extend noble drink talk control guitar quote")
			require.ErrorIs(t, err, bip39.ErrInvalidMnemonic)
			require.Equal(t, Wallet{}, wallet)
		})
	})

	t.Run("custom composed wordlist accepted literally", func(t *testing.T) {
		origList := bip39.GetWordList()
		customList := slices.Clone(origList)
		customList[0] = "\u00e1bandon"
		bip39.SetWordList(customList)
		t.Cleanup(func() {
			bip39.SetWordList(origList)
		})

		customMnemonic := strings.Repeat("\u00e1bandon ", 11) + "about"
		wallet, err := FromMnemonicLegacy(customMnemonic)
		require.NoError(t, err)
		require.NotEmpty(t, wallet.ClassicAddress)
	})
}

func TestFromMnemonicInvalidWords(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		mnemonic string
	}{
		{name: "uppercase word", mnemonic: "ASSAULT rare scout seed design extend noble drink talk control guitar quote"},
		{name: "invalid checksum", mnemonic: "assault rare scout seed design extend noble drink talk control guitar assault"},
		{name: "eleven words", mnemonic: "assault rare scout seed design extend noble drink talk control guitar"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := FromMnemonic(tc.mnemonic, nil)
			require.ErrorIs(t, err, bip39.ErrInvalidMnemonic)
			_, err = FromMnemonicLegacy(tc.mnemonic)
			require.ErrorIs(t, err, bip39.ErrInvalidMnemonic)
		})
	}
}

func TestFromMnemonicOptions(t *testing.T) {
	t.Parallel()

	const (
		bip39Mnemonic = "assault rare scout seed design extend noble drink talk control guitar quote"
		bip39Pub      = "035953FCD81D001CF634EB44A87940F3F98ADF2483D09C914BAED0539BE50F385D"
		bip39Priv     = "0013FC461CA5799F1357C8130AF703CBA7E9C28E072C6CA8F7DEF8601CDE98F394"
		bip39Addr     = types.Address("rJUr92pXcNtH6PtFfbRhHCo469XmPrbTJU")
		masterAddr    = "rUAi7pipxGpYfPNg3LtPcf2ApiS8aw9A93"
	)

	defaultWallet := Wallet{
		PublicKey:      bip39Pub,
		PrivateKey:     bip39Priv,
		ClassicAddress: bip39Addr,
	}

	t.Run("BIP39 default, custom paths, and MasterAddress", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name     string
			opts     *MnemonicOptions
			expected Wallet
		}{
			{
				name:     "nil options uses default path",
				opts:     nil,
				expected: defaultWallet,
			},
			{
				name:     "empty options matches nil options",
				opts:     &MnemonicOptions{},
				expected: defaultWallet,
			},
			{
				name:     "explicit default path matches nil options",
				opts:     &MnemonicOptions{DerivationPath: "m/44'/144'/0'/0/0"},
				expected: defaultWallet,
			},
			{
				name: "custom child index 1",
				opts: &MnemonicOptions{DerivationPath: "m/44'/144'/0'/0/1"},
				expected: Wallet{
					PublicKey:      "034BB7CEB03B18BED4F938002ECF656713DC4D5660664B417C80AAE8E9DCC60ABB",
					PrivateKey:     "00B3D42805510BC6BB3C771E36F3B9F4ADC434846068E52550FE78CC8EB0050442",
					ClassicAddress: "rw6wPrzjooPHfFgySHgxJ76HukokMeoeWj",
				},
			},
			{
				name: "hardened path m/0'/0'",
				opts: &MnemonicOptions{DerivationPath: "m/0'/0'"},
				expected: Wallet{
					PublicKey:      "020A6FA4F61320E794326D3DF36E70307CAE327E8C1DB68A323425A302F303A014",
					PrivateKey:     "00FF9B99E05421568189B954807A53E28D2B6FD86456A6BF3BA25FC28685C484D3",
					ClassicAddress: "rhhZnpugdA4Gx3NT7CXP748e3AGpq1qiKS",
				},
			},
			{
				name: "hardened path m/336'/0' with leading-zero intermediate key",
				opts: &MnemonicOptions{DerivationPath: "m/336'/0'"},
				expected: Wallet{
					PublicKey:      "02A947D2365674C865779CC3FDBDBDFC17BF91CC709D5CA85F9947144CFBDA9C36",
					PrivateKey:     "00EB9461A06F566FA0D1A9E0659C32133089F06CE7863655495BC7712EC206AA2E",
					ClassicAddress: "rDjm9Yw4e47KijZqXd6CZEnLULDGKjgJEA",
				},
			},
			{
				name: "root master path m",
				opts: &MnemonicOptions{DerivationPath: "m"},
				expected: Wallet{
					PublicKey:      "03DF0085CC7C8D17CCD33FD451C8E9A1D85E119611FECE7A3AE8A7FE5724FA855F",
					PrivateKey:     "007ED744E213D51A18F6B57FEC01125DD19468BE0FF5CDA579478120BCD7A2DB5C",
					ClassicAddress: "rfThoZFmmJjcthizNXk1i2eAZ1hizxBHKw",
				},
			},
			{
				name: "regular-key classic MasterAddress override",
				opts: &MnemonicOptions{MasterAddress: masterAddr},
				expected: Wallet{
					PublicKey:      bip39Pub,
					PrivateKey:     bip39Priv,
					ClassicAddress: masterAddr,
				},
			},
			{
				name: "untagged X-address MasterAddress normalized to classic",
				opts: &MnemonicOptions{MasterAddress: "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ"},
				expected: Wallet{
					PublicKey:      bip39Pub,
					PrivateKey:     bip39Priv,
					ClassicAddress: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				w, err := FromMnemonic(bip39Mnemonic, tc.opts)
				require.NoError(t, err)
				assert.Equal(t, tc.expected, w)
			})
		}
	})

	t.Run("invalid derivation paths", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name string
			path string
		}{
			{name: "missing m prefix", path: "44'/144'/0'/0/0"},
			{name: "trailing slash", path: "m/"},
			{name: "empty segment", path: "m/44'//0"},
			{name: "non-numeric segment", path: "m/44'/abc/0"},
			{name: "h-hardened syntax rejected", path: "m/44h/144h/0h/0/0"},
			{name: "signed positive index", path: "m/+1"},
			{name: "negative index", path: "m/-1"},
			{name: "index >= 2^31", path: "m/2147483648"},
			{name: "bare apostrophe", path: "m/'"},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				w, err := FromMnemonic(bip39Mnemonic, &MnemonicOptions{DerivationPath: tc.path})
				require.ErrorIs(t, err, ErrInvalidDerivationPath)
				assert.Equal(t, Wallet{}, w)
			})
		}
	})

	t.Run("MasterAddress error wiring", func(t *testing.T) {
		t.Parallel()

		w, err := FromMnemonic(bip39Mnemonic, &MnemonicOptions{MasterAddress: "not-a-valid-address"})
		require.ErrorIs(t, err, ErrInvalidMasterAddress)
		assert.Equal(t, Wallet{}, w)
	})
}
