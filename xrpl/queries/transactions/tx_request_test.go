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
	t.Parallel()
	const validHash = "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F"
	tests := []struct {
		name     string
		req      *transactions.TxRequest
		wantErr  error
		wantJSON string
	}{
		{
			name:     "transaction hash only",
			req:      &transactions.TxRequest{Transaction: validHash},
			wantJSON: `{"transaction":"` + validHash + `"}`,
		},
		{
			name:     "transaction hash zero shorthand",
			req:      &transactions.TxRequest{Transaction: "0"},
			wantJSON: `{"transaction":"0"}`,
		},
		{
			name:     "ctid only omits transaction",
			req:      &transactions.TxRequest{CTID: "C000000100000000"},
			wantJSON: `{"ctid":"C000000100000000"}`,
		},
		{
			name:     "lowercase ctid allowed",
			req:      &transactions.TxRequest{CTID: "c000000100000000"},
			wantJSON: `{"ctid":"c000000100000000"}`,
		},
		{
			name:     "exact 1000 ledger range allowed",
			req:      &transactions.TxRequest{Transaction: validHash, MinLedger: 12, MaxLedger: 1012},
			wantJSON: `{"transaction":"` + validHash + `","min_ledger":12,"max_ledger":1012}`,
		},
		{
			name:     "single bound min_ledger only allowed",
			req:      &transactions.TxRequest{Transaction: validHash, MinLedger: 12},
			wantJSON: `{"transaction":"` + validHash + `","min_ledger":12}`,
		},
		{
			name:    "malformed transaction hash",
			req:     &transactions.TxRequest{Transaction: "ABC"},
			wantErr: common.ErrInvalidTxHash,
		},
		{
			name:    "malformed ctid",
			req:     &transactions.TxRequest{CTID: "bad"},
			wantErr: common.ErrInvalidCTID,
		},
		{
			name:    "ctid wrong prefix",
			req:     &transactions.TxRequest{CTID: "D000000100000000"},
			wantErr: common.ErrInvalidCTID,
		},
		{
			name:    "swapped ledger bounds",
			req:     &transactions.TxRequest{Transaction: validHash, MinLedger: 20, MaxLedger: 10},
			wantErr: common.ErrInvalidLedgerRange,
		},
		{
			name:    "excessive ledger range 1001",
			req:     &transactions.TxRequest{Transaction: validHash, MinLedger: 12, MaxLedger: 1013},
			wantErr: common.ErrExcessiveTxLedgerRange,
		},
		{
			name:    "neither set",
			req:     &transactions.TxRequest{},
			wantErr: transactions.ErrInvalidTxRequest,
		},
		{
			name:    "both set",
			req:     &transactions.TxRequest{Transaction: validHash, CTID: "C000000100000000"},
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
	t.Parallel()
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

	t.Run("reusing v2 TxResponse clears stale fields across JSON and binary modes", func(t *testing.T) {
		jsonPayload := `{
  "hash": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
  "meta": {"AffectedNodes": [], "TransactionIndex": 1, "TransactionResult": "tesSUCCESS"},
  "tx_json": {"TransactionType": "Payment"},
  "validated": true
}`
		binPayload := `{
  "hash": "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB",
  "meta_blob": "201C0000",
  "tx_blob": "120000",
  "validated": true
}`
		var reused transactions.TxResponse
		require.NoError(t, json.Unmarshal([]byte(jsonPayload), &reused))
		require.Equal(t, "Payment", reused.TxJSON["TransactionType"])
		require.Equal(t, "tesSUCCESS", reused.Meta.TransactionResult)

		require.NoError(t, json.Unmarshal([]byte(binPayload), &reused))
		require.Equal(t, types.Hash256("BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"), reused.Hash)
		require.Equal(t, "120000", reused.TxBlob)
		require.Equal(t, "201C0000", reused.MetaBlob)
		require.Nil(t, reused.TxJSON)
		require.Empty(t, reused.Meta.TransactionResult)

		var rawJSON map[string]any
		require.NoError(t, json.Unmarshal([]byte(jsonPayload), &rawJSON))
		require.NoError(t, clientinternal.DecodeResultInto(rawJSON, &reused))
		require.Empty(t, reused.TxBlob)
		require.Empty(t, reused.MetaBlob)
		require.Equal(t, "Payment", reused.TxJSON["TransactionType"])

		var rawBin map[string]any
		require.NoError(t, json.Unmarshal([]byte(binPayload), &rawBin))
		require.NoError(t, clientinternal.DecodeResultInto(rawBin, &reused))
		require.Nil(t, reused.TxJSON)
		require.Empty(t, reused.Meta.TransactionResult)
		require.Equal(t, "120000", reused.TxBlob)
	})
}
