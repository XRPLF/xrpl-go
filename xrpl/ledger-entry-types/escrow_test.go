package ledger

import (
	"encoding/json"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/testutil"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestEscrowSponsor(t *testing.T) {
	for _, amount := range []string{
		`"10000"`,
		`{"currency":"USD","issuer":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","value":"10"}`,
		`{"mpt_issuance_id":"00000001A407AF5856CE97C4D485191ACFDCB37A7DEB3EDC","value":"10"}`,
	} {
		t.Run(amount, func(t *testing.T) {
			fixture := `{"LedgerEntryType":"Escrow","Amount":` + amount + `,"Sequence":42,"Sponsor":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","IssuerNode":"ABCDEF"}`
			var escrow Escrow
			require.NoError(t, json.Unmarshal([]byte(fixture), &escrow))
			require.Equal(t, uint32(42), escrow.Sequence)
			require.Equal(t, types.Address("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"), escrow.Sponsor)
			require.Equal(t, "ABCDEF", escrow.IssuerNode)
			encoded, err := json.Marshal(escrow)
			require.NoError(t, err)
			var decoded Escrow
			require.NoError(t, json.Unmarshal(encoded, &decoded))
			require.Equal(t, escrow, decoded)
			// The custom decoder must also clear a previously populated Sequence and Sponsor.
			require.NoError(t, json.Unmarshal([]byte(`{"Amount":`+amount+`}`), &escrow))
			require.Zero(t, escrow.Sequence)
			require.Empty(t, escrow.Sponsor)
			encoded, err = json.Marshal(escrow)
			require.NoError(t, err)
			require.NotContains(t, string(encoded), `"Sequence"`)
			require.NotContains(t, string(encoded), `"Sponsor"`)
		})
	}
}

func TestEscrow(t *testing.T) {
	var s Object = &Escrow{
		LedgerEntryType:   EscrowEntry,
		Flags:             0,
		Account:           "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		Amount:            types.XRPCurrencyAmount(10000),
		CancelAfter:       545440232,
		Condition:         "A0258020A82A88B2DF843A54F58772E4A3861866ECDB4157645DD9AE528C1D3AEEDABAB6810120",
		Destination:       "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
		DestinationNode:   "0000000000000000",
		DestinationTag:    23480,
		FinishAfter:       545354132,
		OwnerNode:         "0000000000000000",
		PreviousTxnID:     "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
		PreviousTxnLgrSeq: 28991004,
		SourceTag:         11747,
	}

	j := `{
	"LedgerEntryType": "Escrow",
	"Flags": 0,
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"Amount": "10000",
	"CancelAfter": 545440232,
	"Condition": "A0258020A82A88B2DF843A54F58772E4A3861866ECDB4157645DD9AE528C1D3AEEDABAB6810120",
	"Destination": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
	"DestinationNode": "0000000000000000",
	"DestinationTag": 23480,
	"FinishAfter": 545354132,
	"OwnerNode": "0000000000000000",
	"PreviousTxnID": "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
	"PreviousTxnLgrSeq": 28991004,
	"SourceTag": 11747
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestEscrowUnmarshalErrors(t *testing.T) {
	tests := []struct {
		name, fixture string
		wantPrefix    string
	}{
		{"invalid Amount", `{"FinishAfter":99,"Amount":"bad"}`, "Escrow.Amount: "},
		{"ordinary field error after valid Account", `{"Account":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","FinishAfter":"bad","Amount":"20"}`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			escrow := Escrow{
				Account:     "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
				Amount:      types.XRPCurrencyAmount(10),
				FinishAfter: 2,
				Sponsor:     "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			}
			before, err := json.Marshal(escrow)
			require.NoError(t, err)
			err = json.Unmarshal([]byte(tt.fixture), &escrow)
			require.Error(t, err)
			if tt.wantPrefix != "" {
				require.ErrorContains(t, err, tt.wantPrefix)
			}
			after, err := json.Marshal(escrow)
			require.NoError(t, err)
			require.Equal(t, string(before), string(after))
		})
	}
}

func TestEscrowUnmarshalNull(t *testing.T) {
	t.Run("top-level null leaves receiver unchanged", func(t *testing.T) {
		escrow := Escrow{
			Account:     "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
			Amount:      types.XRPCurrencyAmount(10),
			FinishAfter: 2,
		}
		want := escrow
		require.NoError(t, escrow.UnmarshalJSON([]byte(" null ")))
		require.Equal(t, want, escrow)
	})

	t.Run("field null clears Amount", func(t *testing.T) {
		escrow := Escrow{
			Account: "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
			Amount:  types.XRPCurrencyAmount(10),
		}
		require.NoError(t, json.Unmarshal([]byte(`{"Account":"rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh","Amount":null}`), &escrow))
		require.Equal(t, types.Address("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"), escrow.Account)
		require.Nil(t, escrow.Amount)
	})
}

func TestEscrow_EntryType(t *testing.T) {
	s := &Escrow{}
	require.Equal(t, EscrowEntry, s.EntryType())
}

func TestEscrowIssuerNodeSerialization(t *testing.T) {
	tests := []struct {
		name         string
		issuerNode   string
		shouldEncode bool
	}{
		{name: "omit empty optional value"},
		{name: "root page", issuerNode: "0", shouldEncode: true},
		{name: "second page returned by rippled", issuerNode: "1", shouldEncode: true},
		{name: "hexadecimal page", issuerNode: "1f", shouldEncode: true},
		{name: "maximum UInt64 page", issuerNode: "FFFFFFFFFFFFFFFF", shouldEncode: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			escrow := &Escrow{
				Amount:     types.XRPCurrencyAmount(1),
				IssuerNode: test.issuerNode,
			}

			encoded, err := json.Marshal(escrow)
			require.NoError(t, err)

			fields := make(map[string]json.RawMessage)
			require.NoError(t, json.Unmarshal(encoded, &fields))
			encodedIssuerNode, ok := fields["IssuerNode"]
			require.Equal(t, test.shouldEncode, ok)
			if test.shouldEncode {
				var issuerNode string
				require.NoError(t, json.Unmarshal(encodedIssuerNode, &issuerNode))
				require.Equal(t, test.issuerNode, issuerNode)
			}

			var decoded Escrow
			require.NoError(t, json.Unmarshal(encoded, &decoded))
			require.Equal(t, test.issuerNode, decoded.IssuerNode)
		})
	}
}

func TestEscrowMPTAmountSerialization(t *testing.T) {
	var s Object = &Escrow{
		LedgerEntryType: EscrowEntry,
		Flags:           0,
		Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		Amount: types.MPTCurrencyAmount{
			MPTIssuanceID: "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF",
			Value:         "10000",
		},
		CancelAfter:       545440232,
		Condition:         "A0258020A82A88B2DF843A54F58772E4A3861866ECDB4157645DD9AE528C1D3AEEDABAB6810120",
		Destination:       "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
		DestinationNode:   "1",
		DestinationTag:    23480,
		FinishAfter:       545354132,
		OwnerNode:         "1",
		PreviousTxnID:     "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
		PreviousTxnLgrSeq: 28991004,
		SourceTag:         11747,
		TransferRate:      1000,
		IssuerNode:        "1",
	}

	j := `{
	"LedgerEntryType": "Escrow",
	"Flags": 0,
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"Amount": {
		"mpt_issuance_id": "1234567890ABCDEF1234567890ABCDEF1234567890ABCDEF",
		"value": "10000"
	},
	"CancelAfter": 545440232,
	"Condition": "A0258020A82A88B2DF843A54F58772E4A3861866ECDB4157645DD9AE528C1D3AEEDABAB6810120",
	"Destination": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
	"DestinationNode": "1",
	"DestinationTag": 23480,
	"FinishAfter": 545354132,
	"OwnerNode": "1",
	"PreviousTxnID": "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
	"PreviousTxnLgrSeq": 28991004,
	"SourceTag": 11747,
	"TransferRate": 1000,
	"IssuerNode": "1"
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}

func TestEscrowIssuedAmountSerialization(t *testing.T) {
	var s Object = &Escrow{
		LedgerEntryType: EscrowEntry,
		Flags:           0,
		Account:         "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
		Amount: types.IssuedCurrencyAmount{
			Issuer:   "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpn",
			Currency: "USD",
			Value:    "10000",
		},
		CancelAfter:       545440232,
		Condition:         "A0258020A82A88B2DF843A54F58772E4A3861866ECDB4157645DD9AE528C1D3AEEDABAB6810120",
		Destination:       "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
		DestinationNode:   "17",
		DestinationTag:    23480,
		FinishAfter:       545354132,
		OwnerNode:         "1f",
		PreviousTxnID:     "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
		PreviousTxnLgrSeq: 28991004,
		SourceTag:         11747,
		TransferRate:      1000,
		IssuerNode:        "1f",
	}

	j := `{
	"LedgerEntryType": "Escrow",
	"Flags": 0,
	"Account": "rLUEXYuLiQptky37CqLcm9USQpPiz5rkpD",
	"Amount": {
		"issuer": "rf1BiGeXwwQoi8Z2ueFYTEXSwuJYfV2Jpn",
		"currency": "USD",
		"value": "10000"
	},
	"CancelAfter": 545440232,
	"Condition": "A0258020A82A88B2DF843A54F58772E4A3861866ECDB4157645DD9AE528C1D3AEEDABAB6810120",
	"Destination": "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
	"DestinationNode": "17",
	"DestinationTag": 23480,
	"FinishAfter": 545354132,
	"OwnerNode": "1f",
	"PreviousTxnID": "C44F2EB84196B9AD820313DBEBA6316A15C9A2D35787579ED172B87A30131DA7",
	"PreviousTxnLgrSeq": 28991004,
	"SourceTag": 11747,
	"TransferRate": 1000,
	"IssuerNode": "1f"
}`

	if err := testutil.SerializeAndDeserialize(t, s, j); err != nil {
		t.Error(err)
	}
}
