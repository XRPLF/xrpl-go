package transactions_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/queries/transactions"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestTxRequestValidateAndMarshal(t *testing.T) {
	tests := []struct {
		name     string
		req      transactions.TxRequest
		wantErr  error
		wantJSON string
	}{
		{
			name:     "transaction hash only",
			req:      transactions.TxRequest{Transaction: "ABC"},
			wantJSON: `{"transaction":"ABC"}`,
		},
		{
			name:     "ctid only omits transaction",
			req:      transactions.TxRequest{CTID: "C000000100000000"},
			wantJSON: `{"ctid":"C000000100000000"}`,
		},
		{
			name:    "neither set",
			req:     transactions.TxRequest{},
			wantErr: transactions.ErrInvalidTxRequest,
		},
		{
			name:    "both set",
			req:     transactions.TxRequest{Transaction: "ABC", CTID: "C000000100000000"},
			wantErr: transactions.ErrInvalidTxRequest,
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

func TestTxResponseV2JSONAndBinaryDecode(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		check   func(t *testing.T, resp transactions.TxResponse)
	}{
		{
			name: "v2 JSON payload",
			payload: `{
  "close_time_iso": "2024-06-01T12:00:00Z",
  "ctid": "C000000100020000",
  "hash": "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 54300932,
  "meta": {
    "AffectedNodes": [],
    "TransactionIndex": 2,
    "TransactionResult": "tesSUCCESS"
  },
  "tx_json": {
    "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
    "TransactionType": "Payment",
    "date": 770472000
  },
  "validated": true
}`,
			check: func(t *testing.T, resp transactions.TxResponse) {
				require.Equal(t, "2024-06-01T12:00:00Z", resp.CloseTimeISO)
				require.Equal(t, "C000000100020000", resp.CTID)
				require.Equal(t, common.LedgerHash("842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8"), resp.LedgerHash)
				require.Equal(t, common.LedgerIndex(54300932), resp.LedgerIndex)
				require.Equal(t, "tesSUCCESS", resp.Meta.TransactionResult)
				require.Equal(t, "Payment", resp.TxJSON["TransactionType"])
				require.Empty(t, resp.TxBlob)
				require.Empty(t, resp.MetaBlob)
				require.True(t, resp.Validated)
			},
		},
		{
			name: "v2 binary payload",
			payload: `{
  "close_time_iso": "2024-06-01T12:00:00Z",
  "ctid": "C000000100020000",
  "hash": "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 54300932,
  "meta_blob": "201C00000000",
  "tx_blob": "1200002280000000",
  "validated": true
}`,
			check: func(t *testing.T, resp transactions.TxResponse) {
				require.Equal(t, types.Hash256("E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F"), resp.Hash)
				require.Equal(t, "C000000100020000", resp.CTID)
				require.Equal(t, "1200002280000000", resp.TxBlob)
				require.Equal(t, "201C00000000", resp.MetaBlob)
				require.Nil(t, resp.TxJSON)
				require.True(t, resp.Validated)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotJSON transactions.TxResponse
			require.NoError(t, json.Unmarshal([]byte(tt.payload), &gotJSON))
			tt.check(t, gotJSON)

			var raw map[string]any
			dec := json.NewDecoder(strings.NewReader(tt.payload))
			dec.UseNumber()
			require.NoError(t, dec.Decode(&raw))

			var gotClient transactions.TxResponse
			require.NoError(t, clientinternal.DecodeResultInto(raw, &gotClient))
			tt.check(t, gotClient)
		})
	}
}
