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
		req      *transactions.TxRequest
		wantErr  error
		wantJSON string
	}{
		{
			name:     "transaction hash only",
			req:      &transactions.TxRequest{Transaction: "ABC"},
			wantJSON: `{"transaction":"ABC"}`,
		},
		{
			name:     "ctid only omits transaction",
			req:      &transactions.TxRequest{CTID: "C000000100000000"},
			wantJSON: `{"ctid":"C000000100000000"}`,
		},
		{
			name:    "neither set",
			req:     &transactions.TxRequest{},
			wantErr: transactions.ErrInvalidTxRequest,
		},
		{
			name:    "both set",
			req:     &transactions.TxRequest{Transaction: "ABC", CTID: "C000000100000000"},
			wantErr: transactions.ErrInvalidTxRequest,
		},
		{
			name:    "nil receiver",
			req:     nil,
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
	t.Run("v2 JSON payload", func(t *testing.T) {
		payload := `{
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
}`
		var gotJSON transactions.TxResponse
		require.NoError(t, json.Unmarshal([]byte(payload), &gotJSON))
		require.Equal(t, "2024-06-01T12:00:00Z", gotJSON.CloseTimeISO)
		require.Equal(t, "C000000100020000", gotJSON.CTID)
		require.Equal(t, common.LedgerHash("842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8"), gotJSON.LedgerHash)
		require.Equal(t, common.LedgerIndex(54300932), gotJSON.LedgerIndex)
		require.Equal(t, "tesSUCCESS", gotJSON.Meta.TransactionResult)
		require.Equal(t, "Payment", gotJSON.TxJSON["TransactionType"])
		require.Empty(t, gotJSON.TxBlob)
		require.Empty(t, gotJSON.MetaBlob)
		require.True(t, gotJSON.Validated)

		var raw map[string]any
		dec := json.NewDecoder(strings.NewReader(payload))
		dec.UseNumber()
		require.NoError(t, dec.Decode(&raw))

		var gotClient transactions.TxResponse
		require.NoError(t, clientinternal.DecodeResultInto(raw, &gotClient))
		require.Equal(t, gotJSON.CloseTimeISO, gotClient.CloseTimeISO)
		require.Equal(t, gotJSON.CTID, gotClient.CTID)
		require.Equal(t, gotJSON.LedgerHash, gotClient.LedgerHash)
		require.Equal(t, gotJSON.LedgerIndex, gotClient.LedgerIndex)
		require.Equal(t, gotJSON.Meta.TransactionResult, gotClient.Meta.TransactionResult)
		require.Equal(t, gotJSON.TxJSON["TransactionType"], gotClient.TxJSON["TransactionType"])
		require.Empty(t, gotClient.TxBlob)
		require.Empty(t, gotClient.MetaBlob)
		require.True(t, gotClient.Validated)
	})

	t.Run("v2 binary payload", func(t *testing.T) {
		payload := `{
  "close_time_iso": "2024-06-01T12:00:00Z",
  "ctid": "C000000100020000",
  "hash": "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 54300932,
  "meta_blob": "201C00000000",
  "tx_blob": "1200002280000000",
  "validated": true
}`
		var gotJSON transactions.TxResponse
		require.NoError(t, json.Unmarshal([]byte(payload), &gotJSON))
		require.Equal(t, types.Hash256("E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F"), gotJSON.Hash)
		require.Equal(t, "C000000100020000", gotJSON.CTID)
		require.Equal(t, "1200002280000000", gotJSON.TxBlob)
		require.Equal(t, "201C00000000", gotJSON.MetaBlob)
		require.Nil(t, gotJSON.TxJSON)
		require.True(t, gotJSON.Validated)

		var raw map[string]any
		dec := json.NewDecoder(strings.NewReader(payload))
		dec.UseNumber()
		require.NoError(t, dec.Decode(&raw))

		var gotClient transactions.TxResponse
		require.NoError(t, clientinternal.DecodeResultInto(raw, &gotClient))
		require.Equal(t, gotJSON, gotClient)
	})
}
