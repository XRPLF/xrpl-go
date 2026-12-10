package v1_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	txv1 "github.com/XRPLF/xrpl-go/xrpl/queries/transactions/v1"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestTxRequestV1ValidateAndMarshal(t *testing.T) {
	tests := []struct {
		name     string
		req      txv1.TxRequest
		wantErr  error
		wantJSON string
	}{
		{
			name:     "transaction hash only",
			req:      txv1.TxRequest{Transaction: "ABC"},
			wantJSON: `{"transaction":"ABC"}`,
		},
		{
			name:     "ctid only omits transaction",
			req:      txv1.TxRequest{CTID: "C000000100000000"},
			wantJSON: `{"ctid":"C000000100000000"}`,
		},
		{
			name:    "neither set",
			req:     txv1.TxRequest{},
			wantErr: txv1.ErrInvalidTxRequest,
		},
		{
			name:    "both set",
			req:     txv1.TxRequest{Transaction: "ABC", CTID: "C000000100000000"},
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
	t.Run("v1 root-level JSON payload", func(t *testing.T) {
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
  "validated": true
}`

		var gotJSON txv1.TxResponse
		require.NoError(t, json.Unmarshal([]byte(payload), &gotJSON))
		require.Equal(t, uint(770472000), gotJSON.Date)
		require.Equal(t, "C000000100020000", gotJSON.CtID)
		require.Equal(t, types.Hash256("E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F"), gotJSON.Hash)
		require.Equal(t, common.LedgerIndex(54300932), gotJSON.LedgerIndex)
		require.Equal(t, "tesSUCCESS", gotJSON.Meta.TransactionResult)
		require.Equal(t, "Payment", gotJSON.Tx["TransactionType"])
		require.Equal(t, "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", gotJSON.Tx["Account"])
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
}
