package binarycodec

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/stretchr/testify/require"
)

func TestDefinitionFieldsRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]any
		expected string
	}{
		{
			name: "MPTokenIssuanceCreate ImmutableFlags uses UInt32 field 53",
			input: map[string]any{
				"TransactionType": "MPTokenIssuanceCreate",
				"Account":         "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
				"ImmutableFlags":  uint32(4),
			},
			expected: "120036203500000004811495F14B0E44F78A264E41713C64B5F89242540EE2",
		},
		{
			name: "MPTokenIssuanceSet capability uses transaction Flags",
			input: map[string]any{
				"TransactionType":   "MPTokenIssuanceSet",
				"Account":           "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"MPTokenIssuanceID": "000004C463C52827307480341125DA0577DEFC38405B0E3E",
				"Flags":             uint32(8),
			},
			expected: "12003822000000088114D28B177E48D9A8D057E70F7E464B498367281B980115000004C463C52827307480341125DA0577DEFC38405B0E3E",
		},
		{
			name: "MPTokenIssuanceSet ImmutableFlags uses UInt32 field 53",
			input: map[string]any{
				"TransactionType":   "MPTokenIssuanceSet",
				"Account":           "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				"MPTokenIssuanceID": "000004C463C52827307480341125DA0577DEFC38405B0E3E",
				"ImmutableFlags":    uint32(4),
			},
			expected: "1200382035000000048114D28B177E48D9A8D057E70F7E464B498367281B980115000004C463C52827307480341125DA0577DEFC38405B0E3E",
		},
		{
			name: "MPTokenIssuance ReferenceHolding",
			input: map[string]any{
				"LedgerEntryType":  "MPTokenIssuance",
				"ReferenceHolding": "A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9",
			},
			expected: "11007E5027A738A1E6E8505E1FC77BBB9FEF84FF9A9C609F2739E0F9573CDD6367100A0AA9",
		},
		{
			name: "ConfidentialMPTConvert BlindingFactor uses Hash256 field 40",
			input: map[string]any{
				"TransactionType": "ConfidentialMPTConvert",
				"Account":         "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
				"MPTAmount":       "100",
				"BlindingFactor":  "1E617B6FA885D8F2C1F22AFED8053BAACDEFEEEA4813EEDA30B6DF517851A509",
			},
			expected: "120055301A000000000000006450281E617B6FA885D8F2C1F22AFED8053BAACDEFEEEA4813EEDA30B6DF517851A509811495F14B0E44F78A264E41713C64B5F89242540EE2",
		},
		{
			name: "ConfidentialMPTSend commitments use Blob fields 45 and 46",
			input: map[string]any{
				"TransactionType":   "ConfidentialMPTSend",
				"Account":           "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
				"AmountCommitment":  "02E65F6CAA5D1F1910EB95345B222D906874BE7A6E75B1AD7CCF52C6A767089BFA",
				"BalanceCommitment": "03596B2A176A8255A62FE5718A054A6B3E318B122F3F2FD783D551E0F17F628BB6",
			},
			expected: "120058702D2102E65F6CAA5D1F1910EB95345B222D906874BE7A6E75B1AD7CCF52C6A767089BFA702E2103596B2A176A8255A62FE5718A054A6B3E318B122F3F2FD783D551E0F17F628BB6811495F14B0E44F78A264E41713C64B5F89242540EE2",
		},
		{
			name: "MPTokenIssuance confidential encryption keys and outstanding amount",
			input: map[string]any{
				"LedgerEntryType":               "MPTokenIssuance",
				"ConfidentialOutstandingAmount": "100",
				"IssuerEncryptionKey":           "0287729B8FC5820EA0264CCB119D831913CF186E3B575B23B277127FDBD5F15897",
				"AuditorEncryptionKey":          "0351E792649D0108D02C7138ED2C77548276C563646CC250A28D6A312D8D78F3D2",
			},
			expected: "11007E302000000000000000647023210287729B8FC5820EA0264CCB119D831913CF186E3B575B23B277127FDBD5F15897702C210351E792649D0108D02C7138ED2C77548276C563646CC250A28D6A312D8D78F3D2",
		},
		{
			name: "DirectoryNode MPT book assets",
			input: map[string]any{
				"LedgerEntryType": "DirectoryNode",
				"TakerPaysMPT":    "00000002430427B80BD2D09D36B70B969E12801065F22308",
				"TakerGetsMPT":    "00000003430427B80BD2D09D36B70B969E12801065F22308",
			},
			expected: "110064031500000002430427B80BD2D09D36B70B969E12801065F22308041500000003430427B80BD2D09D36B70B969E12801065F22308",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := Encode(tt.input)
			require.NoError(t, err)
			require.Equal(t, tt.expected, encoded)

			decoded, err := Decode(encoded)
			require.NoError(t, err)
			require.Equal(t, tt.input, decoded)
		})
	}
}

func TestEncode(t *testing.T) {
	tt := []struct {
		description string
		input       map[string]any
		output      string
		expectedErr error
	}{
		{
			description: "large test tx",
			input: map[string]any{
				"Account":       "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
				"Expiration":    uint32(595640108),
				"Fee":           "10",
				"Flags":         uint32(524288),
				"OfferSequence": uint32(1752791),
				"Sequence":      uint32(1752792),
				"SigningPubKey": "03EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3",
				"TakerGets":     "15000000000",
				"TakerPays": map[string]any{
					"currency": "USD",
					"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
					"value":    "7072.8",
				},
				"TransactionType": "OfferCreate",
				"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
				"Paths": []any{
					[]any{
						map[string]any{
							"account":  "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							"type":     1,
							"type_hex": "0000000000000001",
						},
						map[string]any{
							"currency": "XRP",
							"type":     16,
							"type_hex": "0000000000000010",
						},
					},
					[]any{
						map[string]any{
							"account":  "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpn",
							"type":     1,
							"type_hex": "0000000000000001",
						},
						map[string]any{
							"account":  "rMwjYedjc7qqtKYVLiAccJSmCwih4LnE2q",
							"type":     1,
							"type_hex": "0000000000000001",
						},
						map[string]any{
							"currency": "XRP",
							"type":     16,
							"type_hex": "0000000000000010",
						},
					},
					[]any{
						map[string]any{
							"account":  "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpn",
							"type":     1,
							"type_hex": "0000000000000001",
						},
						map[string]any{
							"account":  "rMwjYedjc7qqtKYVLiAccJSmCwih4LnE2q",
							"type":     1,
							"type_hex": "0000000000000001",
						},
						map[string]any{
							"currency": "XRP",
							"type":     16,
							"type_hex": "0000000000000010",
						},
					},
				},
				"Memos": []any{
					map[string]any{
						"Memo": map[string]any{
							"MemoData": "04C4D46544659A2D58525043686174",
						},
					},
				},
				"LedgerEntryType": "RippleState",
				"TransferFee":     30874,
				"CloseResolution": 25,
				"OwnerNode":       "0000018446744073",
				"Amendments": []string{
					"73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
					"73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
				},
				"EmailHash":         "73734B611DDA23D3F5F62E20A173B78A",
				"TakerPaysCurrency": "73734B611DDA23D3F5F62E20A173B78AB8406AC5",
				"Digest":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
			},
			output:      "11007212000714789A220008000024001ABED82A2380BF2C2019001ABED73400000184467440734173734B611DDA23D3F5F62E20A173B78A501573734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C64D55920AC9391400000000000000000000000000055534400000000000A20B3C85F482532A9578DBB3950B85CA06594D165400000037E11D60068400000000000000A732103EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3744630440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C8114DD76483FACDEE26E60D8A586BB58D09F27045C46F9EA7D0F04C4D46544659A2D58525043686174E1F1011019011173734B611DDA23D3F5F62E20A173B78AB8406AC5011201F3B1997562FD742B54D4EBDEA1D6AEA3D4906B8F100000000000000000000000000000000000000000FF014B4E9C06F24296074F7BC48F92A97916C6DC5EA901DD39C650A96EDA48334E70CC4A85B8B2E8502CD3100000000000000000000000000000000000000000FF014B4E9C06F24296074F7BC48F92A97916C6DC5EA901DD39C650A96EDA48334E70CC4A85B8B2E8502CD31000000000000000000000000000000000000000000003134073734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
			expectedErr: nil,
		},
		{
			description: "zero issued currency amount",
			input: map[string]any{
				"LowLimit": map[string]any{
					"currency": "LUC",
					"issuer":   "rsygE5ynt2iSasscfCCeqaGBGiFKMCAUu7",
					"value":    "0",
				},
			},
			output:      "6680000000000000000000000000000000000000004C5543000000000020A85019EA62B48F79EB67273B797EB916438FA4",
			expectedErr: nil,
		},
		{
			description: "successfully serialized signed transaction 1",
			input: map[string]any{
				"Account":       "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
				"Expiration":    uint32(595640108),
				"Fee":           "10",
				"Flags":         uint32(524288),
				"OfferSequence": uint32(1752791),
				"Sequence":      uint32(1752792),
				"SigningPubKey": "03EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3",
				"TakerGets":     "15000000000",
				"TakerPays": map[string]any{
					"currency": "USD",
					"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
					"value":    "7072.8",
				},
				"TransactionType": "OfferCreate",
				"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
				"hash":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
			},
			output:      "120007220008000024001ABED82A2380BF2C2019001ABED764D55920AC9391400000000000000000000000000055534400000000000A20B3C85F482532A9578DBB3950B85CA06594D165400000037E11D60068400000000000000A732103EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3744630440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C8114DD76483FACDEE26E60D8A586BB58D09F27045C46",
			expectedErr: nil,
		},
		{
			description: "successfully serialized signed transaction 2",
			input: map[string]any{
				"TransactionType": "EscrowFinish",
				"Flags":           uint32(2147483648),
				"Sequence":        uint32(1),
				"OfferSequence":   uint32(11),
				"Fee":             "10101",
				"SigningPubKey":   "0268D79CD579D077750740FA18A2370B7C2018B2714ECE70BA65C38D223E79BC9C",
				"TxnSignature":    "3045022100F06FB54049D6D50142E5CF2E2AC21946AF305A13E2A2D4BA881B36484DD01A540220311557EC8BEF536D729605A4CB4D4DC51B1E37C06C93434DD5B7651E1E2E28BF",
				"Account":         "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
				"Owner":           "r9NpyVfLfUG8hatuCCHKzosyDtKnBdsEN3",
				"Memos": []any{
					map[string]any{
						"Memo": map[string]any{
							"MemoData": "04C4D46544659A2D58525043686174",
						},
					},
				},
			},
			output:      "1200022280000000240000000120190000000B68400000000000277573210268D79CD579D077750740FA18A2370B7C2018B2714ECE70BA65C38D223E79BC9C74473045022100F06FB54049D6D50142E5CF2E2AC21946AF305A13E2A2D4BA881B36484DD01A540220311557EC8BEF536D729605A4CB4D4DC51B1E37C06C93434DD5B7651E1E2E28BF811452C7F01AD13B3CA9C1D133FA8F3482D2EF08FA7D82145A380FBD236B6A1CD14B939AD21101E5B6B6FFA2F9EA7D0F04C4D46544659A2D58525043686174E1F1",
			expectedErr: nil,
		},
		{
			description: "successfully serialized signed transaction 3",
			input: map[string]any{
				"Account":            "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp",
				"Amount":             "10000000",
				"Destination":        "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp",
				"Fee":                "12",
				"Flags":              uint32(0),
				"LastLedgerSequence": uint32(9902014),
				"Memos": []any{
					map[string]any{
						"Memo": map[string]any{
							"MemoData": "7274312E312E31",
							"MemoType": "636C69656E74",
						},
					},
				},
				"Paths": []any{
					[]any{
						map[string]any{
							"account":  "rPDXxSZcuVL3ZWoyU82bcde3zwvmShkRyF",
							"type":     1,
							"type_hex": "0000000000000001",
						},
						map[string]any{
							"currency": "XRP",
							"type":     16,
							"type_hex": "0000000000000010",
						},
					},
					[]any{
						map[string]any{
							"account":  "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpn",
							"type":     1,
							"type_hex": "0000000000000001",
						},
						map[string]any{
							"account":  "rMwjYedjc7qqtKYVLiAccJSmCwih4LnE2q",
							"type":     1,
							"type_hex": "0000000000000001",
						},
						map[string]any{
							"currency": "XRP",
							"type":     16,
							"type_hex": "0000000000000010",
						},
					},
				},
				"SendMax": map[string]any{
					"currency": "USD",
					"issuer":   "rweYz56rfmQ98cAdRaeTxQS9wVMGnrdsFp",
					"value":    "0.6275558355",
				},
				"Sequence":        uint32(842),
				"SigningPubKey":   "0379F17CFA0FFD7518181594BE69FE9A10471D6DE1F4055C6D2746AFD6CF89889E",
				"TransactionType": "Payment",
				"TxnSignature":    "3045022100D55ED1953F860ADC1BC5CD993ABB927F48156ACA31C64737865F4F4FF6D015A80220630704D2BD09C8E99F26090C25F11B28F5D96A1350454402C2CED92B39FFDBAF",
				"hash":            "B521424226FC100A2A802FE20476A5F8426FD3F720176DC5CCCE0D75738CC208",
			},
			expectedErr: nil,
			output:      "1200002200000000240000034A201B009717BE61400000000098968068400000000000000C69D4564B964A845AC0000000000000000000000000555344000000000069D33B18D53385F8A3185516C2EDA5DEDB8AC5C673210379F17CFA0FFD7518181594BE69FE9A10471D6DE1F4055C6D2746AFD6CF89889E74473045022100D55ED1953F860ADC1BC5CD993ABB927F48156ACA31C64737865F4F4FF6D015A80220630704D2BD09C8E99F26090C25F11B28F5D96A1350454402C2CED92B39FFDBAF811469D33B18D53385F8A3185516C2EDA5DEDB8AC5C6831469D33B18D53385F8A3185516C2EDA5DEDB8AC5C6F9EA7C06636C69656E747D077274312E312E31E1F1011201F3B1997562FD742B54D4EBDEA1D6AEA3D4906B8F100000000000000000000000000000000000000000FF014B4E9C06F24296074F7BC48F92A97916C6DC5EA901DD39C650A96EDA48334E70CC4A85B8B2E8502CD310000000000000000000000000000000000000000000",
		},
		{
			description: "serialize OwnerNode example - UInt64",
			input:       map[string]any{"OwnerNode": "18446744073"},
			output:      "340000018446744073",
			expectedErr: nil,
		},
		{
			description: "serialize LedgerEntryType example - UInt8",
			input:       map[string]any{"LedgerEntryType": "RippleState"},
			output:      "110072",
			expectedErr: nil,
		},
		{
			description: "serialize int example - UInt8",
			input:       map[string]any{"CloseResolution": 25},
			output:      "011019",
			expectedErr: nil,
		},
		{
			description: "serialize hash 128",
			input:       map[string]any{"EmailHash": "73734B611DDA23D3F5F62E20A173B78A"},
			output:      "4173734B611DDA23D3F5F62E20A173B78A",
			expectedErr: nil,
		},
		{
			description: "hash128 wrong length",
			input:       map[string]any{"EmailHash": "73734B611DDA23D3F5F62E20A173"},
			output:      "",
			expectedErr: &types.ErrInvalidHashLength{Expected: 16},
		},
		{
			description: "serialize hash 160",
			input:       map[string]any{"TakerPaysCurrency": "73734B611DDA23D3F5F62E20A173B78AB8406AC5"},
			output:      "011173734B611DDA23D3F5F62E20A173B78AB8406AC5",
			expectedErr: nil,
		},
		{
			description: "hash160 wrong length",
			input:       map[string]any{"TakerPaysCurrency": "73734B611DDA23D3F5F62E20A173B789"},
			output:      "",
			expectedErr: &types.ErrInvalidHashLength{Expected: 20},
		},
		{
			description: "serialize hash 256",
			input:       map[string]any{"Digest": "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C"},
			output:      "501573734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
			expectedErr: nil,
		},
		{
			description: "hash256 wrong length",
			input:       map[string]any{"Digest": "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F537"},
			output:      "",
			expectedErr: &types.ErrInvalidHashLength{Expected: 32},
		},
		{
			description: "serialize Vector256 successfully,",
			input:       map[string]any{"Amendments": []string{"73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C", "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C"}},
			output:      "03134073734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
			expectedErr: nil,
		},
		{
			description: "invalid input for Vector256 - not a string array",
			input:       map[string]any{"Amendments": []int{1, 2, 3}},
			output:      "",
			expectedErr: &types.ErrInvalidVector256Type{Got: "[]int"},
		},
		{
			description: "invalid input for Vector256 - wrong hash length",
			input:       map[string]any{"Amendments": []string{"73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C56342689", "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06"}},
			output:      "",
			expectedErr: &types.ErrInvalidHashLength{Expected: types.HashLengthBytes},
		},
		{
			description: "serialize STObject correctly",
			input: map[string]any{
				"Memo": map[string]any{
					"MemoType": "04C4D46544659A2D58525043686174",
				},
			},
			output:      "EA7C0F04C4D46544659A2D58525043686174E1",
			expectedErr: nil,
		},
		{
			description: "reject Generic field with unsupported Unknown type",
			input:       map[string]any{"Generic": "value"},
			output:      "",
			expectedErr: errors.New(`unknown field type: type "Unknown", field "Generic"`),
		},
		{
			description: "invalid pathset",
			input: map[string]any{
				"Paths": []any{
					map[string]any{
						"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
						"currency": "USD",
						"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
					},
					map[string]any{
						"account":  "rDTXLQ7ZKZVKz33zJbHjgVShjsBnqMBhmN",
						"currency": "USD",
						"issuer":   "r3Y6vCE8XqfZmYBRngy22uFYkmz3y9eCRA",
					},
				},
			},
			output:      "",
			expectedErr: types.ErrInvalidPathSet,
		},
		{
			description: "reject non-string Memos MemoData blob",
			input: map[string]any{
				"Memos": []any{
					map[string]any{
						"Memo": map[string]any{
							"MemoData": float64(1),
						},
					},
				},
			},
			output:      "",
			expectedErr: types.ErrBlobNotString,
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			got, err := Encode(tc.input)

			if tc.expectedErr != nil {
				require.Error(t, err)
				if !errors.Is(err, tc.expectedErr) {
					require.EqualError(t, err, tc.expectedErr.Error())
				}
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.output, got)
			}
		})
	}
}

func TestIssuedCurrencyXAddressEncodingParity(t *testing.T) {
	const (
		classicIssuer         = "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"
		mainnetXAddress       = "X7WZKEeNVS2p9Tire9DtNFkzWBZbFtJHWxDjN9fCrBGqVA4"
		mainnetTaggedXAddress = "X7WZKEeNVS2p9Tire9DtNFkzWBZbFtSiS2eDBib7svZXuc2"
	)

	amount := func(issuer string) map[string]any {
		return map[string]any{
			"currency": "USD",
			"issuer":   issuer,
			"value":    "7072.8",
		}
	}
	transaction := func(issuer string) map[string]any {
		return map[string]any{"TakerPays": amount(issuer)}
	}

	classicEncoded, err := Encode(transaction(classicIssuer))
	require.NoError(t, err)

	testnetXAddress, err := addresscodec.ClassicAddressToXAddress(classicIssuer, 0, false, true)
	require.NoError(t, err)
	zeroTaggedAddress, err := addresscodec.ClassicAddressToXAddress(classicIssuer, 0, true, false)
	require.NoError(t, err)
	testnetTaggedAddress, err := addresscodec.ClassicAddressToXAddress(classicIssuer, 123, true, true)
	require.NoError(t, err)
	tests := []struct {
		name        string
		address     string
		wantErr     bool
		expectedErr error
	}{
		{name: "mainnet tagless address", address: mainnetXAddress},
		{name: "testnet tagless address", address: testnetXAddress},
		{name: "mainnet tagged address", address: mainnetTaggedXAddress, wantErr: true, expectedErr: types.ErrAccountIDTagNotAllowed},
		{name: "explicit zero tag", address: zeroTaggedAddress, wantErr: true, expectedErr: types.ErrAccountIDTagNotAllowed},
		{name: "testnet tagged address", address: testnetTaggedAddress, wantErr: true, expectedErr: types.ErrAccountIDTagNotAllowed},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			xAddressEncoded, err := Encode(transaction(test.address))
			if test.wantErr {
				require.Error(t, err)
				if test.expectedErr != nil {
					require.ErrorIs(t, err, test.expectedErr)
				}
				return
			}

			require.NoError(t, err)
			require.Equal(t, classicEncoded, xAddressEncoded)

			decoded, err := Decode(xAddressEncoded)
			require.NoError(t, err)
			require.Equal(t, amount(classicIssuer), decoded["TakerPays"])
		})
	}
}

func TestMPTUInt64FieldsUseDecimalJSON(t *testing.T) {
	tests := []struct {
		field  string
		header string
	}{
		{field: "MaximumAmount", header: "3018"},
		{field: "OutstandingAmount", header: "3019"},
		{field: "MPTAmount", header: "301A"},
		{field: "LockedAmount", header: "301D"},
		{field: "ConfidentialOutstandingAmount", header: "3020"},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			encoded, err := Encode(map[string]any{tt.field: "10000"})
			require.NoError(t, err)
			require.Equal(t, tt.header+"0000000000002710", encoded)

			decoded, err := Decode(encoded)
			require.NoError(t, err)
			require.Equal(t, "10000", decoded[tt.field])
		})
	}
}

func TestUInt64NonAmountFieldRemainsHexadecimal(t *testing.T) {
	encoded, err := Encode(map[string]any{"OwnerNode": "10000"})
	require.NoError(t, err)
	require.Equal(t, "340000000000010000", encoded)

	decoded, err := Decode(encoded)
	require.NoError(t, err)
	require.Equal(t, "0000000000010000", decoded["OwnerNode"])
}

func TestMPTUInt64FieldsRejectInvalidDecimalJSON(t *testing.T) {
	for _, value := range []string{"", "-1", "+1", "1.0", "0x10", "18446744073709551616"} {
		t.Run(value, func(t *testing.T) {
			_, err := Encode(map[string]any{"MaximumAmount": value})
			require.ErrorIs(t, err, types.ErrInvalidUInt64String)
		})
	}
}

func TestEncodeDoesNotMutateInput(t *testing.T) {
	tx := map[string]any{
		"Account":         "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
		"Fee":             "10",
		"Sequence":        uint32(1752792),
		"SigningPubKey":   "03EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3",
		"TransactionType": "Payment",
		"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
		"hash":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
		"Amount": map[string]any{
			"currency": "USD",
			"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			"value":    "100",
		},
		"Memos": []any{
			map[string]any{
				"Memo": map[string]any{
					"MemoData": "04C4D46544659A2D58525043686174",
				},
			},
		},
	}
	expected := map[string]any{
		"Account":         "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
		"Fee":             "10",
		"Sequence":        uint32(1752792),
		"SigningPubKey":   "03EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3",
		"TransactionType": "Payment",
		"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
		"hash":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
		"Amount": map[string]any{
			"currency": "USD",
			"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			"value":    "100",
		},
		"Memos": []any{
			map[string]any{
				"Memo": map[string]any{
					"MemoData": "04C4D46544659A2D58525043686174",
				},
			},
		},
	}

	_, err := Encode(tx)

	require.NoError(t, err)
	require.Equal(t, expected, tx)
}

func TestDecode(t *testing.T) {
	tt := []struct {
		description string
		input       string
		output      map[string]any
		expectedErr error
	}{
		{
			description: "zero issued currency amount",
			output: map[string]any{
				"LowLimit": map[string]any{
					"currency": "LUC",
					"issuer":   "rsygE5ynt2iSasscfCCeqaGBGiFKMCAUu7",
					"value":    "0",
				},
			},
			input:       "6680000000000000000000000000000000000000004C5543000000000020A85019EA62B48F79EB67273B797EB916438FA4",
			expectedErr: nil,
		},
		{
			description: "decode tx1",
			input:       "120007220008000024001ABED82A2380BF2C2019001ABED764D55920AC9391400000000000000000000000000055534400000000000A20B3C85F482532A9578DBB3950B85CA06594D165400000037E11D60068400000000000000A732103EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3744630440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C8114DD76483FACDEE26E60D8A586BB58D09F27045C46",
			output: map[string]any{
				"Account":       "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
				"Expiration":    uint32(595640108),
				"Fee":           "10",
				"Flags":         uint32(524288),
				"OfferSequence": uint32(1752791),
				"Sequence":      uint32(1752792),
				"SigningPubKey": "03EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3",
				"TakerGets":     "15000000000",
				"TakerPays": map[string]any{
					"currency": "USD",
					"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
					"value":    "7072.8",
				},
				"TransactionType": "OfferCreate",
				"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
			},
			expectedErr: nil,
		},
		{
			description: "deserialize Uint64 correctly",
			input:       "34000000044B82FA09",
			output:      map[string]any{"OwnerNode": "000000044B82FA09"},
			expectedErr: nil,
		},
		{
			description: "deserialize Uint16 LedgerEntryType",
			input:       "110072",
			output:      map[string]any{"LedgerEntryType": "RippleState"},
			expectedErr: nil,
		},
		{
			description: "deserialize Uint16 TransferFee",
			input:       "14789A",
			output:      map[string]any{"TransferFee": 30874},
			expectedErr: nil,
		},
		{
			description: "deserialize Uint8 int correctly",
			input:       "011019",
			output:      map[string]any{"CloseResolution": 25},
			expectedErr: nil,
		},
		{
			description: "deserialize Vector256 successfully,",
			input:       "03134073734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
			output:      map[string]any{"Amendments": []string{"73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C", "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C"}},
			expectedErr: nil,
		},
		{
			description: "deserialize hash 128",
			input:       "4173734B611DDA23D3F5F62E20A173B78A",
			output:      map[string]any{"EmailHash": "73734B611DDA23D3F5F62E20A173B78A"},
			expectedErr: nil,
		},
		{
			description: "deserialize hash 160",
			input:       "011173734B611DDA23D3F5F62E20A173B78AB8406AC5",
			output:      map[string]any{"TakerPaysCurrency": "73734B611DDA23D3F5F62E20A173B78AB8406AC5"},
			expectedErr: nil,
		},
		{
			description: "deserialize hash 256",
			input:       "501573734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
			output:      map[string]any{"Digest": "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C"},
			expectedErr: nil,
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			act, err := Decode(tc.input)
			if tc.expectedErr != nil {
				require.Error(t, err, tc.expectedErr.Error())
				require.Nil(t, act)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.output, act)
			}
		})
	}
}

func TestEmptyVector256JSONRoundTrip(t *testing.T) {
	const wire = "021300"
	decoded, err := Decode(wire)
	require.NoError(t, err)

	data, err := json.Marshal(decoded)
	require.NoError(t, err)
	require.JSONEq(t, `{"Hashes":[]}`, string(data))

	var fields map[string]any
	require.NoError(t, json.Unmarshal(data, &fields))
	encoded, err := Encode(fields)
	require.NoError(t, err)
	require.Equal(t, wire, encoded)
}

func TestEncodeDecodeInt32_LoanScale(t *testing.T) {
	tt := []struct {
		description string
		input       map[string]any
	}{
		{
			description: "negative LoanScale",
			input: map[string]any{
				"Borrower":              "rs5fUokF7Y5bxNkstM4p4JYHgqzYkFamCg",
				"GracePeriod":           uint32(60),
				"LoanBrokerID":          "18F91BD8009DAF09B5E4663BE7A395F5F193D0657B12F8D1E781EB3D449E8151",
				"LoanScale":             int32(-11),
				"LoanSequence":          uint32(1),
				"NextPaymentDueDate":    uint32(822779431),
				"PaymentInterval":       uint32(400),
				"PaymentRemaining":      uint32(1),
				"PeriodicPayment":       "10000",
				"PrincipalOutstanding":  "10000",
				"StartDate":             uint32(822779031),
				"TotalValueOutstanding": "10000",
				"LedgerEntryType":       "Loan",
			},
		},
		{
			description: "positive LoanScale",
			input: map[string]any{
				"Borrower":              "rs5fUokF7Y5bxNkstM4p4JYHgqzYkFamCg",
				"GracePeriod":           uint32(60),
				"LoanBrokerID":          "18F91BD8009DAF09B5E4663BE7A395F5F193D0657B12F8D1E781EB3D449E8151",
				"LoanScale":             int32(5),
				"LoanSequence":          uint32(1),
				"NextPaymentDueDate":    uint32(822779431),
				"PaymentInterval":       uint32(400),
				"PaymentRemaining":      uint32(1),
				"PeriodicPayment":       "10000",
				"PrincipalOutstanding":  "10000",
				"StartDate":             uint32(822779031),
				"TotalValueOutstanding": "10000",
				"LedgerEntryType":       "Loan",
			},
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			encoded, err := Encode(tc.input)
			require.NoError(t, err)
			require.NotEmpty(t, encoded)

			decoded, err := Decode(encoded)
			require.NoError(t, err)
			require.Equal(t, tc.input, decoded)
		})
	}
}

func TestEncodeForMultisigning(t *testing.T) {
	tt := []struct {
		description string
		json        map[string]any
		accountID   string
		output      string
		expectedErr error
	}{
		{
			description: "serialize tx1 for signing correctly",
			json: map[string]any{
				"Account":       "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
				"Expiration":    uint32(595640108),
				"Fee":           "10",
				"Flags":         uint32(524288),
				"OfferSequence": uint32(1752791),
				"Sequence":      uint32(1752792),
				"SigningPubKey": "",
				"TakerGets":     "15000000000",
				"TakerPays": map[string]any{
					"currency": "USD",
					"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
					"value":    "7072.8",
				},
				"TransactionType": "OfferCreate",
				"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
				"hash":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
			},
			accountID:   "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
			output:      "534D5400120007220008000024001ABED82A2380BF2C2019001ABED764D55920AC9391400000000000000000000000000055534400000000000A20B3C85F482532A9578DBB3950B85CA06594D165400000037E11D60068400000000000000A73008114DD76483FACDEE26E60D8A586BB58D09F27045C46DD76483FACDEE26E60D8A586BB58D09F27045C46",
			expectedErr: nil,
		},
		{
			description: "SigningPubKey empty string",
			json: map[string]any{
				"Account":       "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
				"Expiration":    uint32(595640108),
				"Fee":           "10",
				"Flags":         uint32(524288),
				"OfferSequence": uint32(1752791),
				"Sequence":      uint32(1752792),
				"SigningPubKey": "",
				"TakerGets":     "15000000000",
				"TakerPays": map[string]any{
					"currency": "USD",
					"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
					"value":    "7072.8",
				},
				"TransactionType": "OfferCreate",
				"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
				"hash":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
			},
			accountID:   "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
			output:      "534D5400120007220008000024001ABED82A2380BF2C2019001ABED764D55920AC9391400000000000000000000000000055534400000000000A20B3C85F482532A9578DBB3950B85CA06594D165400000037E11D60068400000000000000A73008114DD76483FACDEE26E60D8A586BB58D09F27045C46DD76483FACDEE26E60D8A586BB58D09F27045C46",
			expectedErr: nil,
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			got, err := EncodeForMultisigning(tc.json, tc.accountID)

			if tc.expectedErr != nil {
				require.EqualError(t, err, tc.expectedErr.Error())
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.output, got)
			}
		})
	}
}

func TestEncodeForMultisigningDoesNotMutateInput(t *testing.T) {
	tx := map[string]any{
		"Account":         "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
		"Fee":             "10",
		"Sequence":        uint32(1752792),
		"SigningPubKey":   "",
		"TransactionType": "Payment",
		"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
		"hash":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
		"Amount": map[string]any{
			"currency": "USD",
			"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			"value":    "100",
		},
		"Memos": []any{
			map[string]any{
				"Memo": map[string]any{
					"MemoData": "04C4D46544659A2D58525043686174",
				},
			},
		},
	}
	expected := map[string]any{
		"Account":         "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
		"Fee":             "10",
		"Sequence":        uint32(1752792),
		"SigningPubKey":   "",
		"TransactionType": "Payment",
		"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
		"hash":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
		"Amount": map[string]any{
			"currency": "USD",
			"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			"value":    "100",
		},
		"Memos": []any{
			map[string]any{
				"Memo": map[string]any{
					"MemoData": "04C4D46544659A2D58525043686174",
				},
			},
		},
	}

	_, err := EncodeForMultisigning(tx, "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys")

	require.NoError(t, err)
	require.Equal(t, expected, tx)
}

func TestEncodeForSigningClaim(t *testing.T) {
	const channel = "43904CBFCDCEC530B4037871F86EE90BF799DF8D2E0EA564BC8A3F332E4F5FB1"

	tt := []struct {
		description string
		input       map[string]any
		output      string
		expectedErr error
	}{
		{
			description: "successfully encode claim",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "1000",
			},
			output: "434C4D00" + channel + "00000000000003E8",
		},
		{
			description: "successfully encode claim with zero amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "0",
			},
			output: "434C4D00" + channel + "0000000000000000",
		},
		{
			description: "successfully encode claim with amount >= 2^56 (1e17 drops)",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "100000000000000000",
			},
			output: "434C4D00" + channel + "016345785D8A0000",
		},
		{
			description: "successfully encode claim with amount equal to 2^56",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "72057594037927936",
			},
			output: "434C4D00" + channel + "0100000000000000",
		},
		{
			description: "successfully encode claim containing inner 0x40 byte",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "18014398509481984",
			},
			output: "434C4D00" + channel + "0040000000000000",
		},
		{
			description: "successfully encode claim with max uint64 amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "18446744073709551615",
			},
			output: "434C4D00" + channel + "FFFFFFFFFFFFFFFF",
		},
		{
			description: "successfully encode claim with integer amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  1000,
			},
			output: "434C4D00" + channel + "00000000000003E8",
		},
		{
			description: "successfully encode claim with uint64 max amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  uint64(math.MaxUint64),
			},
			output: "434C4D00" + channel + "FFFFFFFFFFFFFFFF",
		},
		{
			description: "successfully encode claim with json.Number amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  json.Number("1000"),
			},
			output: "434C4D00" + channel + "00000000000003E8",
		},
		{
			description: "successfully encode claim with safe float64 integer amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  float64(1000),
			},
			output: "434C4D00" + channel + "00000000000003E8",
		},
		{
			description: "fail to encode claim - no channel",
			input: map[string]any{
				"Amount": "1000",
			},
			expectedErr: ErrSigningClaimFieldNotFound,
		},
		{
			description: "fail to encode claim - no amount",
			input: map[string]any{
				"Channel": channel,
			},
			expectedErr: ErrSigningClaimFieldNotFound,
		},
		{
			description: "fail to encode claim - IOU amount map",
			input: map[string]any{
				"Channel": channel,
				"Amount": map[string]any{
					"currency": "USD",
					"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
					"value":    "10",
				},
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - MPT amount map",
			input: map[string]any{
				"Channel": channel,
				"Amount": map[string]any{
					"mpt_issuance_id": "00000001B5F762798A53D543A014CAF8B297CFF8F2F937E8",
					"value":           "10",
				},
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - uint64 overflow (2^64)",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "18446744073709551616",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - uint64 overflow (2^64 + 5)",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "18446744073709551621",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - negative string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "-1",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - negative zero string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "-0",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - leading plus",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "+10",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - empty string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - whitespace",
			input: map[string]any{
				"Channel": channel,
				"Amount":  " 5 ",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - hex string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "0x10",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - decimal string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "1.5",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - scientific notation string",
			input: map[string]any{
				"Channel": channel,
				"Amount":  "1e3",
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - negative int",
			input: map[string]any{
				"Channel": channel,
				"Amount":  -1,
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - negative int64",
			input: map[string]any{
				"Channel": channel,
				"Amount":  int64(-1),
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - fractional float64",
			input: map[string]any{
				"Channel": channel,
				"Amount":  1.5,
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - negative float64",
			input: map[string]any{
				"Channel": channel,
				"Amount":  float64(-1),
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - float64 exceeding max safe integer",
			input: map[string]any{
				"Channel": channel,
				"Amount":  float64(1 << 53),
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - float64 NaN",
			input: map[string]any{
				"Channel": channel,
				"Amount":  math.NaN(),
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - float64 Inf",
			input: map[string]any{
				"Channel": channel,
				"Amount":  math.Inf(1),
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - negative json.Number",
			input: map[string]any{
				"Channel": channel,
				"Amount":  json.Number("-1"),
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - overflowing json.Number",
			input: map[string]any{
				"Channel": channel,
				"Amount":  json.Number("18446744073709551616"),
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
		{
			description: "fail to encode claim - boolean amount",
			input: map[string]any{
				"Channel": channel,
				"Amount":  true,
			},
			expectedErr: ErrInvalidSigningClaimAmount,
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			got, err := EncodeForSigningClaim(tc.input)

			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.output, got)
			}
		})
	}
}

func TestMPTPathHopEncodeDecode(t *testing.T) {
	const (
		account   = "rsjFqp7jgizfFrfJRmAr7TQXY8E78TFFxr"
		hopIssuer = "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe"
	)
	mptID := "00000001" + strings.Repeat("AA", 20)

	_, hopIssuerBytes, err := addresscodec.DecodeClassicAddressToAccountID(hopIssuer)
	require.NoError(t, err)
	hopIssuerHex := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(
		func() string {
			const hexDigits = "0123456789ABCDEF"
			out := make([]byte, len(hopIssuerBytes)*2)
			for i, b := range hopIssuerBytes {
				out[i*2] = hexDigits[b>>4]
				out[i*2+1] = hexDigits[b&0x0F]
			}
			return string(out)
		}(),
	), " ", ""))
	matchingMPTID := "00000001" + hopIssuerHex

	baseTx := func(paths []any) map[string]any {
		return map[string]any{
			"TransactionType": "Payment",
			"Account":         account,
			"Destination":     hopIssuer,
			"Amount": map[string]any{
				"currency": "USD",
				"issuer":   hopIssuer,
				"value":    "1",
			},
			"Sequence":      uint32(1),
			"Fee":           "12",
			"SigningPubKey": "",
			"Flags":         uint32(0),
			"Paths":         paths,
		}
	}

	t.Run("round-trips an MPT path hop", func(t *testing.T) {
		encoded, err := Encode(baseTx([]any{[]any{map[string]any{"mpt_issuance_id": mptID}}}))
		require.NoError(t, err)

		decoded, err := Decode(encoded)
		require.NoError(t, err)
		require.Equal(t, account, decoded["Account"])
		require.Equal(t, []any{
			[]any{
				map[string]any{
					"mpt_issuance_id": mptID,
					"type":            64,
					"type_hex":        "0000000000000040",
				},
			},
		}, decoded["Paths"])
	})

	t.Run("round-trips an MPT path hop with matching issuer", func(t *testing.T) {
		encoded, err := Encode(baseTx([]any{[]any{map[string]any{
			"mpt_issuance_id": matchingMPTID,
			"issuer":          hopIssuer,
		}}}))
		require.NoError(t, err)

		decoded, err := Decode(encoded)
		require.NoError(t, err)
		require.Equal(t, []any{
			[]any{
				map[string]any{
					"mpt_issuance_id": matchingMPTID,
					"issuer":          hopIssuer,
					"type":            96,
					"type_hex":        "0000000000000060",
				},
			},
		}, decoded["Paths"])
	})

	t.Run("rejects MPT path hop with mismatched issuer", func(t *testing.T) {
		_, err := Encode(baseTx([]any{[]any{map[string]any{
			"mpt_issuance_id": mptID,
			"issuer":          hopIssuer,
		}}}))
		require.ErrorIs(t, err, types.ErrInvalidPathSet)
	})

	t.Run("rejects hop with both currency and mpt_issuance_id", func(t *testing.T) {
		_, err := Encode(baseTx([]any{[]any{map[string]any{
			"currency":        "USD",
			"mpt_issuance_id": mptID,
		}}}))
		require.ErrorIs(t, err, types.ErrInvalidPathSet)
	})

	t.Run("rejects empty path hop", func(t *testing.T) {
		_, err := Encode(baseTx([]any{[]any{
			map[string]any{"account": hopIssuer},
			map[string]any{},
		}}))
		require.ErrorIs(t, err, types.ErrInvalidPathSet)
	})

	t.Run("rejects decoding a path hop type byte with an unknown bit set", func(t *testing.T) {
		blob, err := Encode(baseTx([]any{[]any{map[string]any{"account": hopIssuer}}}))
		require.NoError(t, err)

		hop := "01" + hopIssuerHex
		idx := strings.Index(blob, hop)
		require.Positive(t, idx)
		invalid := blob[:idx] + "80" + blob[idx+len(hop):]

		_, err = Decode(invalid)
		require.ErrorIs(t, err, types.ErrInvalidPathSet)
	})

	t.Run("rejects decoding a PathSet missing the 0x00 terminator after an MPT hop", func(t *testing.T) {
		// Field header 0112 = Paths (type 18, field 1), followed by 0x40 + 24-byte MPT ID with no 0x00 terminator.
		_, err := Decode("011240" + mptID)
		require.ErrorIs(t, err, types.ErrInvalidPathSet)
	})

	t.Run("rejects decoding a PathSet with a truncated MPT issuance ID", func(t *testing.T) {
		// Field header 0112 = Paths, followed by 0x40 and only 20 bytes instead of 24.
		_, err := Decode("011240" + mptID[:40])
		require.Error(t, err)
	})
}

func TestUInt64FieldRejectsOutOfRangeNumericInput(t *testing.T) {
	_, err := Encode(map[string]any{"HighNode": math.Pow(2, 64)})
	require.ErrorIs(t, err, types.ErrInvalidUInt64String)
}

func TestEncodeForSigningDoesNotMutateInput(t *testing.T) {
	tx := map[string]any{
		"Account":         "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
		"Fee":             "10",
		"Sequence":        uint32(1752792),
		"SigningPubKey":   "03EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3",
		"TransactionType": "Payment",
		"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
		"hash":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
		"Amount": map[string]any{
			"currency": "USD",
			"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			"value":    "100",
		},
		"Memos": []any{
			map[string]any{
				"Memo": map[string]any{
					"MemoData": "04C4D46544659A2D58525043686174",
				},
			},
		},
	}
	expected := map[string]any{
		"Account":         "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
		"Fee":             "10",
		"Sequence":        uint32(1752792),
		"SigningPubKey":   "03EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3",
		"TransactionType": "Payment",
		"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
		"hash":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
		"Amount": map[string]any{
			"currency": "USD",
			"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
			"value":    "100",
		},
		"Memos": []any{
			map[string]any{
				"Memo": map[string]any{
					"MemoData": "04C4D46544659A2D58525043686174",
				},
			},
		},
	}

	_, err := EncodeForSigning(tx)

	require.NoError(t, err)
	require.Equal(t, expected, tx)
}

func TestEncodeForSigning(t *testing.T) {
	tt := []struct {
		description string
		input       map[string]any
		output      string
		expectedErr error
	}{
		{
			description: "reject Generic signing field with unsupported Unknown type",
			input:       map[string]any{"Generic": "value"},
			output:      "",
			expectedErr: errors.New(`unknown field type: type "Unknown", field "Generic"`),
		},
		{
			description: "serialize STObject for signing correctly",
			input: map[string]any{
				"Memo": map[string]any{
					"MemoType": "04C4D46544659A2D58525043686174",
				},
			},
			output:      "53545800EA7C0F04C4D46544659A2D58525043686174E1",
			expectedErr: nil,
		},
		{
			description: "serialize tx1 for signing correctly",
			input: map[string]any{
				"Account":       "rMBzp8CgpE441cp5PVyA9rpVV7oT8hP3ys",
				"Expiration":    uint32(595640108),
				"Fee":           "10",
				"Flags":         uint32(524288),
				"OfferSequence": uint32(1752791),
				"Sequence":      uint32(1752792),
				"SigningPubKey": "03EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE3",
				"TakerGets":     "15000000000",
				"TakerPays": map[string]any{
					"currency": "USD",
					"issuer":   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
					"value":    "7072.8",
				},
				"TransactionType": "OfferCreate",
				"TxnSignature":    "30440220143759437C04F7B61F012563AFE90D8DAFC46E86035E1D965A9CED282C97D4CE02204CFD241E86F17E011298FC1A39B63386C74306A5DE047E213B0F29EFA4571C2C",
				"hash":            "73734B611DDA23D3F5F62E20A173B78AB8406AC5015094DA53F53D39B9EDB06C",
			},
			output:      "53545800120007220008000024001ABED82A2380BF2C2019001ABED764D55920AC9391400000000000000000000000000055534400000000000A20B3C85F482532A9578DBB3950B85CA06594D165400000037E11D60068400000000000000A732103EE83BB432547885C219634A1BC407A9DB0474145D69737D09CCDC63E1DEE7FE38114DD76483FACDEE26E60D8A586BB58D09F27045C46",
			expectedErr: nil,
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			got, err := EncodeForSigning(tc.input)

			if tc.expectedErr != nil {
				require.EqualError(t, err, tc.expectedErr.Error())
				require.Empty(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.output, got)
			}
		})
	}
}

func TestEncodeForSigningBatch(t *testing.T) {
	const (
		outerAccount  = "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2"
		batchAccount  = "rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp"
		signerAccount = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
		txID1         = "ABE4871E9083DF66727045D49DEEDD3A6F166EB7F8D1E92FE868F02E76B2C5CA"
		txID2         = "795AAC88B59E95C3497609749127E69F12958BC016C600C770AEEB1474C840B4"
		payloadPrefix = "42434800" +
			"95F14B0E44F78A264E41713C64B5F89242540EE2" +
			"00000005" +
			"00000001" +
			"00000002" + txID1 + txID2 +
			"C1D81FB31C42392BA1570431F1CBCBEEBBEF50E1"
	)

	validInput := func() map[string]any {
		return map[string]any{
			"account":      outerAccount,
			"sequence":     uint32(5),
			"flags":        uint32(1),
			"txIDs":        []string{txID1, txID2},
			"batchAccount": batchAccount,
		}
	}

	tt := []struct {
		description string
		input       func() map[string]any
		output      string
		expectedErr error
	}{
		{
			description: "pass - single-signed Batch signer",
			input:       validInput,
			output:      payloadPrefix,
		},
		{
			description: "pass - multi-signed Batch signer",
			input: func() map[string]any {
				input := validInput()
				input["signerAccount"] = signerAccount
				return input
			},
			output: payloadPrefix + "B5F762798A53D543A014CAF8B297CFF8F2F937E8",
		},
		{
			description: "fail - missing outer account",
			input: func() map[string]any {
				input := validInput()
				delete(input, "account")
				return input
			},
			expectedErr: ErrBatchAccountFieldNotFound,
		},
		{
			description: "fail - missing outer sequence",
			input: func() map[string]any {
				input := validInput()
				delete(input, "sequence")
				return input
			},
			expectedErr: ErrBatchSequenceFieldNotFound,
		},
		{
			description: "fail - missing flags",
			input: func() map[string]any {
				input := validInput()
				delete(input, "flags")
				return input
			},
			expectedErr: ErrBatchFlagsFieldNotFound,
		},
		{
			description: "fail - missing transaction IDs",
			input: func() map[string]any {
				input := validInput()
				delete(input, "txIDs")
				return input
			},
			expectedErr: ErrBatchTxIDsFieldNotFound,
		},
		{
			description: "fail - invalid transaction ID array",
			input: func() map[string]any {
				input := validInput()
				input["txIDs"] = "not_an_array"
				return input
			},
			expectedErr: ErrBatchTxIDsNotArray,
		},
		{
			description: "fail - invalid flags type",
			input: func() map[string]any {
				input := validInput()
				input["flags"] = 1
				return input
			},
			expectedErr: ErrBatchFlagsNotUInt32,
		},
		{
			description: "fail - signer account without Batch account",
			input: func() map[string]any {
				input := validInput()
				delete(input, "batchAccount")
				input["signerAccount"] = signerAccount
				return input
			},
			expectedErr: ErrBatchSignerAccountWithoutBatchAccount,
		},
	}

	for _, tc := range tt {
		t.Run(tc.description, func(t *testing.T) {
			got, err := EncodeForSigningBatch(tc.input())

			if tc.expectedErr != nil {
				require.ErrorIs(t, err, tc.expectedErr)
				require.Empty(t, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.output, got)
		})
	}
}

func TestEncodeForSigningBatchCodecErrorsIncludeFieldContext(t *testing.T) {
	const (
		account = "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2"
		txID    = "ABE4871E9083DF66727045D49DEEDD3A6F166EB7F8D1E92FE868F02E76B2C5CA"
	)

	tests := []struct {
		name    string
		field   string
		value   any
		wantErr error
	}{
		{
			name:    "account",
			field:   "account",
			value:   "invalid",
			wantErr: addresscodec.ErrInvalidAddressFormat,
		},
		{
			name:    "sequence",
			field:   "sequence",
			value:   "invalid",
			wantErr: types.ErrUInt32OutOfRange,
		},
		{
			name:    "Batch account",
			field:   "batchAccount",
			value:   "invalid",
			wantErr: addresscodec.ErrInvalidAddressFormat,
		},
		{
			name:    "signer account",
			field:   "signerAccount",
			value:   "invalid",
			wantErr: addresscodec.ErrInvalidAddressFormat,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := map[string]any{
				"account":       account,
				"sequence":      uint32(5),
				"flags":         uint32(1),
				"txIDs":         []string{txID},
				"batchAccount":  account,
				"signerAccount": account,
			}
			input[tc.field] = tc.value

			encoded, err := EncodeForSigningBatch(input)

			require.Empty(t, encoded)
			require.ErrorIs(t, err, tc.wantErr)
			require.ErrorContains(t, err, "BatchV1_1 "+tc.field)
		})
	}
}

func TestEncodeForSigningBatchCodecErrorIncludesTransactionIDIndex(t *testing.T) {
	input := map[string]any{
		"account":  "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
		"sequence": uint32(5),
		"flags":    uint32(1),
		"txIDs": []string{
			"ABE4871E9083DF66727045D49DEEDD3A6F166EB7F8D1E92FE868F02E76B2C5CA",
			"invalid",
		},
	}

	encoded, err := EncodeForSigningBatch(input)

	require.Empty(t, encoded)
	require.ErrorContains(t, err, "BatchV1_1 txIDs[1]")
	var invalidHex *types.ErrInvalidHexString
	require.ErrorAs(t, err, &invalidHex)
}

func TestRoleSigningEncoders(t *testing.T) {
	// Reference bytes from ripple-binary-codec 2.11.0, independent of production constants.
	const (
		account                         = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
		encodedPayment                  = "120000240000000168400000000000000C73008114B5F762798A53D543A014CAF8B297CFF8F2F937E8"
		signerAccountIDSuffix           = "B5F762798A53D543A014CAF8B297CFF8F2F937E8"
		expectedTransactionPrefix       = "53545800"
		expectedTransactionMultiPrefix  = "534D5400"
		expectedCounterpartyPrefix      = "43505400"
		expectedCounterpartyMultiPrefix = "43504D00"
		expectedSponsorPrefix           = "53504E00"
		expectedSponsorMultiPrefix      = "53504D00"
	)

	tests := []struct {
		name         string
		single       func(map[string]any) (string, error)
		multi        func(map[string]any, string) (string, error)
		singlePrefix string
		multiPrefix  string
	}{
		{
			name:         "ordinary",
			single:       EncodeForSigning,
			multi:        EncodeForMultisigning,
			singlePrefix: expectedTransactionPrefix,
			multiPrefix:  expectedTransactionMultiPrefix,
		},
		{
			name:         "counterparty",
			single:       EncodeForSigningCounterparty,
			multi:        EncodeForMultisigningCounterparty,
			singlePrefix: expectedCounterpartyPrefix,
			multiPrefix:  expectedCounterpartyMultiPrefix,
		},
		{
			name:         "sponsor",
			single:       EncodeForSigningSponsor,
			multi:        EncodeForMultisigningSponsor,
			singlePrefix: expectedSponsorPrefix,
			multiPrefix:  expectedSponsorMultiPrefix,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newTransaction := func() map[string]any {
				return map[string]any{
					"TransactionType":       "Payment",
					"Account":               account,
					"Sequence":              uint32(1),
					"Fee":                   "12",
					"SigningPubKey":         "",
					"TxnSignature":          "ABCD",
					"CounterpartySignature": map[string]any{"TxnSignature": "ABCD"},
					"SponsorSignature":      map[string]any{"TxnSignature": "ABCD"},
				}
			}
			tx := newTransaction()
			original := newTransaction()

			single, err := tt.single(tx)
			require.NoError(t, err)
			require.Equal(t, tt.singlePrefix+encodedPayment, single)
			require.Equal(t, original, tx)

			multi, err := tt.multi(tx, account)
			require.NoError(t, err)
			require.Equal(t, tt.multiPrefix+encodedPayment+signerAccountIDSuffix, multi)
			require.Equal(t, original, tx)
		})
	}
}

func TestFeeAmountDeltaRoundTrip(t *testing.T) {
	const feeAmountDeltaHeader = "6022"
	tests := []struct {
		name, input, payload, decoded string
	}{
		{name: "positive", input: "10", payload: "400000000000000A", decoded: "10"},
		{name: "negative", input: "-10", payload: "000000000000000A", decoded: "-10"},
		{name: "zero", input: "0", payload: "4000000000000000", decoded: "0"},
		{name: "negative zero", input: "-0", payload: "4000000000000000", decoded: "0"},
		{name: "negative all zeros", input: "-000", payload: "4000000000000000", decoded: "0"},
		{name: "negative leading zeros", input: "-00010", payload: "000000000000000A", decoded: "-10"},
		{name: "maximum", input: "100000000000000000", payload: "416345785D8A0000", decoded: "100000000000000000"},
		{name: "minimum", input: "-100000000000000000", payload: "016345785D8A0000", decoded: "-100000000000000000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := Encode(map[string]any{"FeeAmountDelta": tt.input})
			require.NoError(t, err)
			require.Equal(t, feeAmountDeltaHeader+tt.payload, encoded)
			decoded, err := Decode(encoded)
			require.NoError(t, err)
			require.Equal(t, map[string]any{"FeeAmountDelta": tt.decoded}, decoded)
		})
	}
}

func TestFeeAmountDeltaNestedRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]any
		expected string
	}{
		{
			name: "object",
			input: map[string]any{
				"FinalFields": map[string]any{"FeeAmountDelta": "-10"},
			},
			expected: "E76022000000000000000AE1",
		},
		{
			name: "array",
			input: map[string]any{
				"AffectedNodes": []any{
					map[string]any{
						"ModifiedNode": map[string]any{
							"FinalFields": map[string]any{"FeeAmountDelta": "-10"},
						},
					},
				},
			},
			expected: "F8E5E76022000000000000000AE1E1F1",
		},
		{
			name: "ordinary fee with signed delta",
			input: map[string]any{
				"Fee":            "12",
				"FeeAmountDelta": "-10",
			},
			expected: "68400000000000000C6022000000000000000A",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := Encode(tt.input)
			require.NoError(t, err)
			require.Equal(t, tt.expected, encoded)
			decoded, err := Decode(encoded)
			require.NoError(t, err)
			require.Equal(t, tt.input, decoded)
		})
	}
}

func TestFeeAmountDeltaRejectsNonStrings(t *testing.T) {
	tests := []struct {
		name  string
		input any
	}{
		{name: "integer", input: 10},
		{name: "float", input: 10.0},
		{name: "JSON number", input: json.Number("10")},
		{name: "boolean", input: true},
		{name: "nil", input: nil},
		{name: "slice", input: []string{"10"}},
		{name: "issued currency", input: map[string]any{
			"currency": "USD", "issuer": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", "value": "10",
		}},
		{name: "MPT", input: map[string]any{
			"mpt_issuance_id": "000000000000000000000000000000000000000000000001", "value": "10",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Encode(map[string]any{"FeeAmountDelta": tt.input})
			require.EqualError(t, err, "invalid amount type")
		})
	}
}

func TestOrdinaryNativeAmountStillRejectsSignedInputs(t *testing.T) {
	for _, field := range []string{"Amount", "Fee"} {
		t.Run(field, func(t *testing.T) {
			for _, input := range []string{"-10", "-00010", "-0", "-000", "+10", "+0", "+000"} {
				_, expectedErr := (&types.Amount{}).FromJSON(input)
				require.Error(t, expectedErr)
				_, err := Encode(map[string]any{field: input})
				require.Equal(t, expectedErr, err)
			}
		})
	}
}

func TestFeeAmountDeltaDecodesExistingNegativeZero(t *testing.T) {
	decoded, err := Decode("60220000000000000000")
	require.NoError(t, err)
	require.Equal(t, map[string]any{"FeeAmountDelta": "-0"}, decoded)
}
