package wallet

import (
	"maps"
	"strings"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/bsv-blockchain/go-sdk/compat/bip39"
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

func TestNewWalletFromMnemonic(t *testing.T) {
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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			wallet, err := FromMnemonic(tc.mnemonic)
			require.NoError(t, err)
			require.Equal(t, tc.publicKey, wallet.PublicKey)
			require.Equal(t, tc.privateKey, wallet.PrivateKey)
			require.Equal(t, tc.classicAddress, wallet.ClassicAddress)
		})
	}
}

func TestFromMnemonicNonCanonicalWhitespace(t *testing.T) {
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
			wallet, err := FromMnemonic(tc.mnemonic)
			require.ErrorIs(t, err, ErrNonCanonicalMnemonic)
			require.ErrorIs(t, err, bip39.ErrInvalidMnemonic)
			require.Nil(t, wallet)
		})
	}
}

func TestFromMnemonicLegacy(t *testing.T) {
	const mnemonic = "midnight help already frost arena force omit physical please dwarf envelope royal dice surge eight often muscle tired blast begin waste fat rescue debate"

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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			wallet, err := FromMnemonicLegacy(tc.mnemonic)
			require.NoError(t, err)
			require.Equal(t, tc.classicAddress, wallet.ClassicAddress)
			require.Equal(t, tc.privateKey, wallet.PrivateKey)
		})
	}
}

func TestFromMnemonicInvalidWords(t *testing.T) {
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
			_, err := FromMnemonic(tc.mnemonic)
			require.ErrorIs(t, err, bip39.ErrInvalidMnemonic)
			_, err = FromMnemonicLegacy(tc.mnemonic)
			require.ErrorIs(t, err, bip39.ErrInvalidMnemonic)
		})
	}
}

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

func TestEnsureClassicAddress(t *testing.T) {
	testCases := []struct {
		name        string
		input       string
		expected    types.Address
		expectedErr error
	}{
		{
			name:     "pass - classic address is returned unchanged",
			input:    "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
			expected: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		},
		{
			name:     "pass - x-address without tag is converted to classic",
			input:    "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ",
			expected: "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		},
		{
			name:        "fail - x-address with explicit zero tag is rejected",
			input:       "XV5sbjUmgPpvXv4ixFWZ5ptAYZ6PD2m4Er6SnvjVLpMWPjR",
			expectedErr: ErrAddressHasTag,
		},
		{
			name:        "fail - x-address with non-zero tag is rejected",
			input:       "X7AcgcsBL6XDcUb289X4mJ8djcdyKaGZMhc9YTE92ehJ2Fu",
			expectedErr: ErrAddressHasTag,
		},
		{
			name:     "pass - non-x-address string is returned unchanged",
			input:    "not-a-valid-address",
			expected: "not-a-valid-address",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ensureClassicAddress(tc.input)
			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expected, got)
		})
	}
}

// TestSignAndMultisignPreserveNestedSliceIdentity pins the shallow-copy contract:
// nested slices in the input transaction are not deep-cloned, and after Sign or
// Multisign the input map's nested values still reference the same underlying
// arrays as before the call.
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

	t.Run("Sign", func(t *testing.T) {
		tx, memosBefore := buildTx()
		contentsBefore := []any{maps.Clone(memosBefore[0].(map[string]any))}

		_, _, err := w.Sign(tx)
		require.NoError(t, err)

		memosAfter, ok := tx["Memos"].([]any)
		require.True(t, ok, "Memos must still be []any in the input map")
		assert.Same(t, &memosBefore[0], &memosAfter[0], "Sign must preserve nested slice identity (shallow copy)")
		assert.Equal(t, contentsBefore, memosAfter, "Sign must not mutate nested slice contents")
	})

	t.Run("Multisign", func(t *testing.T) {
		tx, memosBefore := buildTx()
		contentsBefore := []any{maps.Clone(memosBefore[0].(map[string]any))}

		_, _, err := w.Multisign(tx)
		require.NoError(t, err)

		memosAfter, ok := tx["Memos"].([]any)
		require.True(t, ok, "Memos must still be []any in the input map")
		assert.Same(t, &memosBefore[0], &memosAfter[0], "Multisign must preserve nested slice identity (shallow copy)")
		assert.Equal(t, contentsBefore, memosAfter, "Multisign must not mutate nested slice contents")
	})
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
		sign func(map[string]any) (string, string, error)
	}{
		{name: "Sign", sign: w.Sign},
		{name: "Multisign", sign: w.Multisign},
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
		sign func(map[string]any) (string, string, error)
	}{
		{name: "Sign", sign: w.Sign},
		{name: "Multisign", sign: w.Multisign},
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
			name:  "pass - empty TxnSignature and nil Signers with SigningPubKey",
			extra: map[string]any{"SigningPubKey": "", "TxnSignature": "", "Signers": nil},
		},
	}

	for _, method := range []struct {
		name string
		sign func(map[string]any) (string, string, error)
	}{
		{name: "Sign", sign: w.Sign},
		{name: "Multisign", sign: w.Multisign},
	} {
		t.Run(method.name, func(t *testing.T) {
			wantBlob, wantHash, err := method.sign(baseTx())
			require.NoError(t, err)

			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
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

	methods := []struct {
		name string
		sign func(map[string]any) (string, string, error)
	}{
		{name: "Sign", sign: rejectWallet.Sign},
		{name: "Multisign", sign: rejectWallet.Multisign},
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
		sign func(map[string]any) (string, string, error)
	}{
		{name: "Sign", sign: submitter.Sign},
		{name: "Multisign", sign: submitter.Multisign},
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
