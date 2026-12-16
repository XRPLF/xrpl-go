package v1_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	txv1 "github.com/XRPLF/xrpl-go/xrpl/queries/transactions/v1"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestTxRequestV1ValidateAndMarshal(t *testing.T) {
	t.Parallel()
	const validHash = "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F"
	tests := []struct {
		name     string
		req      *txv1.TxRequest
		wantErr  error
		wantJSON string
	}{
		{
			name:     "transaction hash only",
			req:      &txv1.TxRequest{Transaction: validHash},
			wantJSON: `{"transaction":"` + validHash + `"}`,
		},
		{
			name:     "transaction hash zero shorthand",
			req:      &txv1.TxRequest{Transaction: "0"},
			wantJSON: `{"transaction":"0"}`,
		},
		{
			name:     "ctid only omits transaction",
			req:      &txv1.TxRequest{CTID: "C000000100000000"},
			wantJSON: `{"ctid":"C000000100000000"}`,
		},
		{
			name:     "exact 1000 ledger range allowed",
			req:      &txv1.TxRequest{Transaction: validHash, MinLedger: 12, MaxLedger: 1012},
			wantJSON: `{"transaction":"` + validHash + `","min_ledger":12,"max_ledger":1012}`,
		},
		{
			name:    "malformed transaction hash",
			req:     &txv1.TxRequest{Transaction: "ABC"},
			wantErr: common.ErrInvalidTxHash,
		},
		{
			name:    "malformed ctid",
			req:     &txv1.TxRequest{CTID: "bad"},
			wantErr: common.ErrInvalidCTID,
		},
		{
			name:    "excessive ledger range 1001",
			req:     &txv1.TxRequest{Transaction: validHash, MinLedger: 12, MaxLedger: 1013},
			wantErr: common.ErrExcessiveTxLedgerRange,
		},
		{
			name:    "neither set",
			req:     &txv1.TxRequest{},
			wantErr: txv1.ErrInvalidTxRequest,
		},
		{
			name:    "both set",
			req:     &txv1.TxRequest{Transaction: validHash, CTID: "C000000100000000"},
			wantErr: txv1.ErrInvalidTxRequest,
		},
		{
			name:    "nil receiver",
			req:     nil,
			wantErr: txv1.ErrInvalidTxRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			encoded, err := json.Marshal(tt.req)
			require.NoError(t, err)
			require.JSONEq(t, tt.wantJSON, string(encoded))
		})
	}
}

func TestTxResponseV1JSONAndBinaryDecode(t *testing.T) {
	t.Parallel()
	t.Run("v1 root-level JSON payload with RPC envelope keys", func(t *testing.T) {
		payload := `{
  "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
  "Amount": "1000000",
  "Destination": "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
  "Fee": "12",
  "Sequence": 1,
  "TransactionType": "Payment",
  "ctid": "C000000100020000",
  "date": 770472000,
  "hash": "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
  "inLedger": 54300932,
  "ledger_index": 54300932,
  "meta": {
    "AffectedNodes": [],
    "TransactionIndex": 2,
    "TransactionResult": "tesSUCCESS"
  },
  "status": "success",
  "warning": "load",
  "validated": true
}`
		expectedEncoded := `{
  "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
  "Amount": "1000000",
  "Destination": "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
  "Fee": "12",
  "Sequence": 1,
  "TransactionType": "Payment",
  "ctid": "C000000100020000",
  "date": 770472000,
  "hash": "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
  "inLedger": 54300932,
  "ledger_index": 54300932,
  "meta": {
    "AffectedNodes": [],
    "TransactionIndex": 2,
    "TransactionResult": "tesSUCCESS"
  },
  "validated": true
}`

		var gotJSON txv1.TxResponse
		require.NoError(t, json.Unmarshal([]byte(payload), &gotJSON))
		require.Equal(t, uint(770472000), gotJSON.Date)
		require.Equal(t, "C000000100020000", gotJSON.CtID)
		require.Equal(t, types.Hash256("E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F"), gotJSON.Hash)
		require.Equal(t, common.LedgerIndex(54300932), gotJSON.InLedger)
		require.Equal(t, common.LedgerIndex(54300932), gotJSON.LedgerIndex)
		require.Equal(t, "tesSUCCESS", gotJSON.Meta.TransactionResult)
		require.Equal(t, transaction.FlatTransaction{
			"Account":         "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			"Amount":          "1000000",
			"Destination":     "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
			"Fee":             "12",
			"Sequence":        json.Number("1"),
			"TransactionType": "Payment",
		}, gotJSON.Tx)
		require.Empty(t, gotJSON.TxBlob)
		require.Empty(t, gotJSON.MetaBlob)
		require.True(t, gotJSON.Validated)

		var raw map[string]any
		dec := json.NewDecoder(strings.NewReader(payload))
		dec.UseNumber()
		require.NoError(t, dec.Decode(&raw))

		var gotClient txv1.TxResponse
		require.NoError(t, clientinternal.DecodeResultInto(raw, &gotClient))
		require.Equal(t, gotJSON, gotClient)

		roundTrip, err := json.Marshal(gotJSON)
		require.NoError(t, err)
		require.JSONEq(t, expectedEncoded, string(roundTrip))
	})

	t.Run("v1 binary payload", func(t *testing.T) {
		payload := `{
  "ctid": "C000000100020000",
  "date": 770472000,
  "hash": "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
  "ledger_index": 54300932,
  "meta": "201C00000000",
  "tx": "1200002280000000",
  "validated": true
}`

		var gotJSON txv1.TxResponse
		require.NoError(t, json.Unmarshal([]byte(payload), &gotJSON))
		require.Equal(t, "1200002280000000", gotJSON.TxBlob)
		require.Equal(t, "201C00000000", gotJSON.MetaBlob)
		require.Equal(t, "C000000100020000", gotJSON.CtID)
		require.Nil(t, gotJSON.Tx)
		require.True(t, gotJSON.Validated)

		var raw map[string]any
		dec := json.NewDecoder(strings.NewReader(payload))
		dec.UseNumber()
		require.NoError(t, dec.Decode(&raw))

		var gotClient txv1.TxResponse
		require.NoError(t, clientinternal.DecodeResultInto(raw, &gotClient))
		require.Equal(t, gotJSON, gotClient)

		roundTrip, err := json.Marshal(gotJSON)
		require.NoError(t, err)
		require.JSONEq(t, payload, string(roundTrip))
	})

	t.Run("edge cases: nil receiver, null, empty tx string, malformed tx", func(t *testing.T) {
		var nilResp *txv1.TxResponse
		var inv *json.InvalidUnmarshalError
		require.ErrorAs(t, nilResp.UnmarshalJSON([]byte(`{}`)), &inv)

		existing := txv1.TxResponse{CtID: "KEEP", Validated: true}
		require.NoError(t, json.Unmarshal([]byte(`null`), &existing))
		require.Equal(t, txv1.TxResponse{CtID: "KEEP", Validated: true}, existing)

		var emptyTx txv1.TxResponse
		require.NoError(t, json.Unmarshal([]byte(`{"tx":"","Account":"rA","validated":true}`), &emptyTx))
		require.Empty(t, emptyTx.TxBlob)
		require.Nil(t, emptyTx.Tx)

		for _, bad := range []string{`{"tx":42,"validated":true}`, `{"tx":true,"validated":true}`, `{"tx":[],"validated":true}`} {
			resp := existing
			require.Error(t, json.Unmarshal([]byte(bad), &resp), bad)
			require.Equal(t, existing, resp)
		}
	})

	t.Run("MarshalJSON preserves 64-bit integer precision in envelope meta", func(t *testing.T) {
		resp := txv1.TxResponse{
			Meta: transaction.TxMetadataBuilder{
				TransactionIndex:  9007199254740993,
				TransactionResult: "tesSUCCESS",
			},
			Tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
			},
			Validated: true,
		}
		encoded, err := json.Marshal(resp)
		require.NoError(t, err)
		require.Contains(t, string(encoded), `"TransactionIndex":9007199254740993`)
	})
}
