package v1_test

import (
	"encoding/json"
	"strings"
	"testing"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	txv1 "github.com/XRPLF/xrpl-go/xrpl/queries/transactions/v1"
	"github.com/XRPLF/xrpl-go/xrpl/queries/version"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/stretchr/testify/require"
)

var _ clientinternal.Request = (*txv1.EntryRequest)(nil)

func TestEntryRequestV1Contract(t *testing.T) {
	req := &txv1.EntryRequest{
		LedgerIndex: common.Validated,
		TxHash:      "E08D6E9754025BA2534A7870EC605E0601F03ECE063687D1A1D7157B953C6E9F",
	}
	require.Equal(t, "transaction_entry", req.Method())
	require.Equal(t, version.RippledAPIV1, req.APIVersion())
	req.SetAPIVersion(1)
	require.Equal(t, 1, req.Version)
	require.NoError(t, req.Validate())

	empty := &txv1.EntryRequest{}
	require.ErrorIs(t, empty.Validate(), txv1.ErrNoTxHash)
	var nilReq *txv1.EntryRequest
	require.ErrorIs(t, nilReq.Validate(), txv1.ErrNoTxHash)

	var decoded txv1.EntryRequest
	require.NoError(t, json.Unmarshal([]byte(`{"tx_hash":"ABC","ledger_index":42}`), &decoded))
	require.Equal(t, common.LedgerIndex(42), decoded.LedgerIndex)
	require.NoError(t, json.Unmarshal([]byte(`{"tx_hash":"ABC","ledger_index":"validated"}`), &decoded))
	require.Equal(t, common.Validated, decoded.LedgerIndex)
}

func TestEntryResponseV1Decode(t *testing.T) {
	payload := `{
  "ledger_hash": "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
  "ledger_index": 54300932,
  "metadata": {
    "AffectedNodes": [],
    "TransactionIndex": 2,
    "TransactionResult": "tesSUCCESS"
  },
  "tx_json": {
    "Account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
    "TransactionType": "Payment"
  },
  "validated": true
}`

	want := txv1.EntryResponse{
		LedgerHash:  "842B57C1CC0613299A686D3E9F310EC0422C84D3911E5056389AA7E5808A93C8",
		LedgerIndex: 54300932,
		Metadata: transaction.TxMetadataBuilder{
			AffectedNodes:     []transaction.AffectedNode{},
			TransactionIndex:  2,
			TransactionResult: "tesSUCCESS",
		},
		Tx: transaction.FlatTransaction{
			"Account":         "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			"TransactionType": "Payment",
		},
		Validated: true,
	}

	var raw map[string]any
	dec := json.NewDecoder(strings.NewReader(payload))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&raw))

	var gotClient txv1.EntryResponse
	require.NoError(t, clientinternal.DecodeResultInto(raw, &gotClient))
	require.Equal(t, want, gotClient)
}
