package binarycodec

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/stretchr/testify/require"
)

type unlModifyNamedString string

func TestTransactionRawFieldValueOverrides(t *testing.T) {
	for _, txType := range []any{
		"UNLModify",
		unlModifyNamedString("UNLModify"),
		uint16(102),
		int(102),
		int32(102),
		json.Number("102"),
	} {
		overrides, err := transactionRawFieldValueOverrides(definitions.Get(), map[string]any{"TransactionType": txType})
		require.NoError(t, err)
		require.Equal(t, types.RawFieldValueOverrides{"Account": []byte{}}, overrides)
	}

	tests := []struct {
		name            string
		transactionType any
	}{
		{name: "other string", transactionType: "Payment"},
		{name: "other pseudo-transaction string", transactionType: "SetFee"},
		{name: "another pseudo-transaction string", transactionType: "EnableAmendment"},
		{name: "other numeric code", transactionType: uint16(0)},
		{name: "invalid json number string", transactionType: json.Number("UNLModify")},
		{name: "nil", transactionType: nil},
		{name: "uncomparable slice", transactionType: []any{"UNLModify"}},
		{name: "uncomparable map", transactionType: map[string]any{"name": "UNLModify"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var (
				overrides types.RawFieldValueOverrides
				err       error
			)
			require.NotPanics(t, func() {
				overrides, err = transactionRawFieldValueOverrides(definitions.Get(), map[string]any{
					"TransactionType": test.transactionType,
				})
			})
			require.NoError(t, err)
			require.Nil(t, overrides)
		})
	}
}

func TestEncodeUNLModifyAccountOverride(t *testing.T) {
	// This vector is mainnet transaction 80CDD04AC3C26F02C678881C546280C116648C9B116F87320B1CE68490F13907:
	// https://livenet.xrpl.org/transactions/80CDD04AC3C26F02C678881C546280C116648C9B116F87320B1CE68490F13907
	const (
		canonicalBlob = "120066240000000026040B52006840000000000000007300701321EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539810000101101"
		absentBlob    = "120066240000000026040B52006840000000000000007300701321EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D453900101101"
	)

	base := map[string]any{
		"Fee":                "0",
		"LedgerSequence":     uint32(67850752),
		"Sequence":           uint32(0),
		"SigningPubKey":      "",
		"TransactionType":    "UNLModify",
		"UNLModifyDisabling": uint8(1),
		"UNLModifyValidator": "EDB6FC8E803EE8EDC2793F1EC917B2EE41D35255618DEB91D3F9B1FC89B75D4539",
	}

	tests := []struct {
		name            string
		account         any
		accountPresent  bool
		transactionType any
		expected        string
		wantErr         bool
	}{
		{name: "empty", account: "", accountPresent: true, expected: canonicalBlob},
		{name: "zero account", account: xrplZeroAccount, accountPresent: true, expected: canonicalBlob},
		{name: "arbitrary classic account", account: "rUpy3eEg8rqjqfUoLeBnZkscbKbFsKXC3v", accountPresent: true, wantErr: true},
		{name: "non-string", account: uint32(0), accountPresent: true, wantErr: true},
		{
			name:            "named string",
			account:         unlModifyNamedString(xrplZeroAccount),
			accountPresent:  true,
			transactionType: unlModifyNamedString(unlModifyTransactionType),
			expected:        canonicalBlob,
		},
		{
			name:            "uint16 code",
			account:         xrplZeroAccount,
			accountPresent:  true,
			transactionType: uint16(102),
			expected:        canonicalBlob,
		},
		{
			name:            "int code",
			account:         xrplZeroAccount,
			accountPresent:  true,
			transactionType: 102,
			expected:        canonicalBlob,
		},
		{
			name:            "int32 code",
			account:         xrplZeroAccount,
			accountPresent:  true,
			transactionType: int32(102),
			expected:        canonicalBlob,
		},
		{
			name:            "json.Number code",
			account:         xrplZeroAccount,
			accountPresent:  true,
			transactionType: json.Number("102"),
			expected:        canonicalBlob,
		},
		{name: "absent", expected: absentBlob},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tx := make(map[string]any, len(base)+1)
			maps.Copy(tx, base)
			if test.accountPresent {
				tx["Account"] = test.account
			}
			if test.transactionType != nil {
				tx["TransactionType"] = test.transactionType
			}
			before := maps.Clone(tx)

			actual, err := Encode(tx)

			require.Equal(t, before, tx)
			if test.wantErr {
				require.ErrorIs(t, err, ErrInvalidUNLModifyAccount)
				require.Empty(t, actual)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.expected, actual)
		})
	}
}

func TestEncodeOtherPseudoTransactions(t *testing.T) {
	tests := []struct {
		name     string
		tx       map[string]any
		expected string
	}{
		{
			// Mainnet transaction CA4562711E4679FE9317DD767871E90A404C7A8B84FAFD35EC2CF0231F1F6DAF:
			// https://livenet.xrpl.org/transactions/CA4562711E4679FE9317DD767871E90A404C7A8B84FAFD35EC2CF0231F1F6DAF
			name: "EnableAmendment",
			tx: map[string]any{
				"Account":         "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
				"Amendment":       "AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E",
				"Fee":             "0",
				"LedgerSequence":  uint32(84206081),
				"Sequence":        uint32(0),
				"SigningPubKey":   "",
				"TransactionType": "EnableAmendment",
			},
			expected: "1200642400000000260504E2015013AE35ABDEFBDE520372B31C957020B34A7A4A9DC3115A69803A44016477C84D6E684000000000000000730081140000000000000000000000000000000000000000",
		},
		{
			// Mainnet transaction 1C15FEA3E1D50F96B6598607FC773FF1F6E0125F30160144BE0C5CBC52F5151B:
			// https://livenet.xrpl.org/transactions/1C15FEA3E1D50F96B6598607FC773FF1F6E0125F30160144BE0C5CBC52F5151B
			name: "SetFee",
			tx: map[string]any{
				"Account":           "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
				"BaseFee":           "000000000000000A",
				"Fee":               "0",
				"ReferenceFeeUnits": uint32(10),
				"ReserveBase":       uint32(20000000),
				"ReserveIncrement":  uint32(5000000),
				"Sequence":          uint32(0),
				"SigningPubKey":     "",
				"TransactionType":   "SetFee",
			},
			expected: "1200652400000000201E0000000A201F01312D002020004C4B4035000000000000000A684000000000000000730081140000000000000000000000000000000000000000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := Encode(tt.tx)
			require.NoError(t, err)
			require.Equal(t, tt.expected, actual)
		})
	}
}
