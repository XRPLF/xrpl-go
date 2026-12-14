package types

import (
	"encoding/json"
	"testing"

	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	pathtypes "github.com/XRPLF/xrpl-go/xrpl/queries/path/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	txtypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestManifestStreamJSON(t *testing.T) {
	raw := `{
		"type": "manifestReceived",
		"master_key": "nHUFE9prPXPrHcG3SkwP1UzAQbSphqyQkQK9ATXLZsfkezhhda3p",
		"signing_key": "n9Mxf6qD4J55XeLSCEpqaePW4GjoCR5U1ZeGZGJUCNe3bQa4yQbG",
		"seq": 42,
		"signature": "AABBCC",
		"master_signature": "DDEEFF",
		"domain": "example.com",
		"manifest": "00112233"
	}`

	var got ManifestStream
	require.NoError(t, json.Unmarshal([]byte(raw), &got))
	require.Equal(t, ManifestStream{
		Type:            ManifestStreamType,
		MasterKey:       "nHUFE9prPXPrHcG3SkwP1UzAQbSphqyQkQK9ATXLZsfkezhhda3p",
		SigningKey:      "n9Mxf6qD4J55XeLSCEpqaePW4GjoCR5U1ZeGZGJUCNe3bQa4yQbG",
		Seq:             42,
		Signature:       "AABBCC",
		MasterSignature: "DDEEFF",
		Domain:          "example.com",
		Manifest:        "00112233",
	}, got)
}

func TestPathFindStreamJSON(t *testing.T) {
	raw := `{
		"type": "path_find",
		"source_account": "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
		"destination_account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		"destination_amount": "1000000",
		"full_reply": true,
		"id": 7,
		"send_max": "2000000",
		"closed": true,
		"status": "success",
		"alternatives": [
			{
				"paths_computed": [[{"currency": "USD", "issuer": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B"}]],
				"source_amount": "1500000"
			}
		]
	}`

	var got PathFindStream
	require.NoError(t, json.Unmarshal([]byte(raw), &got))
	require.Equal(t, PathFindStream{
		Type:               PathFindStreamType,
		SourceAccount:      txtypes.Address("r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59"),
		DestinationAccount: txtypes.Address("rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"),
		DestinationAmount:  "1000000",
		FullReply:          true,
		ID:                 json.RawMessage(`7`),
		SendMax:            "2000000",
		Closed:             true,
		Status:             "success",
		Alternatives: []pathtypes.Alternative{
			{
				PathsComputed: [][]transaction.PathStep{
					{
						{
							Currency: "USD",
							Issuer:   "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
						},
					},
				},
				SourceAmount: "1500000",
			},
		},
	}, got)

	errRaw := `{
		"type": "path_find",
		"id": 9007199254740993,
		"status": "error",
		"error": "srcActNotFound",
		"error_code": 29,
		"error_message": "Source account not found."
	}`
	var errStream PathFindStream
	require.NoError(t, json.Unmarshal([]byte(errRaw), &errStream))
	require.Equal(t, PathFindStream{
		Type:         PathFindStreamType,
		ID:           json.RawMessage(`9007199254740993`),
		Status:       "error",
		Error:        "srcActNotFound",
		ErrorCode:    29,
		ErrorMessage: "Source account not found.",
	}, errStream)

	strIDRaw := `{"type":"path_find","id":"pf-1","full_reply":false,"alternatives":[]}`
	var strIDStream PathFindStream
	require.NoError(t, json.Unmarshal([]byte(strIDRaw), &strIDStream))
	require.Equal(t, `"pf-1"`, string(strIDStream.ID))
}

func TestServerStatusStreamJSON(t *testing.T) {
	raw := `{
		"type": "serverStatus",
		"server_status": "full",
		"base_fee": 10,
		"load_base": 256,
		"load_factor": 512,
		"load_factor_server": 256,
		"load_factor_fee_escalation": 512,
		"load_factor_fee_queue": 256,
		"load_factor_fee_reference": 256
	}`

	var got ServerStatusStream
	require.NoError(t, json.Unmarshal([]byte(raw), &got))
	require.Equal(t, ServerStatusStream{
		Type:                    ServerStatusStreamType,
		ServerStatus:            "full",
		BaseFee:                 10,
		LoadBase:                256,
		LoadFactor:              512,
		LoadFactorServer:        256,
		LoadFactorFeeEscalation: 512,
		LoadFactorFeeQueue:      256,
		LoadFactorFeeReference:  256,
	}, got)
}

func TestLedgerStreamNetworkID(t *testing.T) {
	zero := uint32(0)
	custom := uint32(21337)

	tests := []struct {
		name      string
		raw       string
		networkID *uint32
	}{
		{
			name:      "omitted network_id decodes as nil",
			raw:       `{"type":"ledgerClosed","ledger_index":10}`,
			networkID: nil,
		},
		{
			name:      "explicit zero network_id is preserved",
			raw:       `{"type":"ledgerClosed","ledger_index":10,"network_id":0}`,
			networkID: &zero,
		},
		{
			name:      "non-zero network_id is preserved",
			raw:       `{"type":"ledgerClosed","ledger_index":10,"network_id":21337}`,
			networkID: &custom,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got LedgerStream
			require.NoError(t, json.Unmarshal([]byte(tt.raw), &got))
			require.Equal(t, tt.networkID, got.NetworkID)
		})
	}
}

func TestValidationStreamExtendedFields(t *testing.T) {
	networkID := uint32(1)
	raw := `{
		"type": "validationReceived",
		"data": "C0FFEE",
		"close_time": 750000000,
		"network_id": 1,
		"flags": 2147483649,
		"full": true,
		"ledger_hash": "ABCDEF",
		"ledger_index": 12345,
		"signature": "SIG",
		"signing_time": 750000001,
		"validation_public_key": "n9Test"
	}`

	var got ValidationStream
	require.NoError(t, json.Unmarshal([]byte(raw), &got))
	require.Equal(t, ValidationStreamType, got.Type)
	require.Equal(t, "C0FFEE", got.Data)
	require.Equal(t, uint64(750000000), got.CloseTime)
	require.Equal(t, &networkID, got.NetworkID)
	require.Equal(t, common.LedgerIndex(12345), got.LedgerIndex)
}

func TestTransactionStreamUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name           string
		raw            string
		expectedTxType string
		expectedHash   common.LedgerHash
		expectedStatus string
		expectedCTID   string
		expectedWarns  []ResponseWarning
	}{
		{
			name: "API v2 payload with status, ctid, and warnings",
			raw: `{
				"type": "transaction",
				"status": "closed",
				"ctid": "C000000100000000",
				"engine_result": "tesSUCCESS",
				"engine_result_code": 0,
				"engine_result_message": "The transaction was applied.",
				"hash": "AABB",
				"ledger_index": 100,
				"validated": true,
				"tx_json": {"TransactionType": "Payment"},
				"warnings": [{"id": 1001, "message": "load warning", "details": {"load": 2}}]
			}`,
			expectedTxType: "Payment",
			expectedHash:   "AABB",
			expectedStatus: "closed",
			expectedCTID:   "C000000100000000",
			expectedWarns: []ResponseWarning{
				{ID: 1001, Message: "load warning", Details: map[string]any{"load": float64(2)}},
			},
		},
		{
			name: "API v1 payload with transaction field and nested hash",
			raw: `{
				"type": "transaction",
				"status": "proposed",
				"engine_result": "tesSUCCESS",
				"validated": false,
				"transaction": {"TransactionType": "OfferCreate", "hash": "V1HASH"}
			}`,
			expectedTxType: "OfferCreate",
			expectedHash:   "V1HASH",
			expectedStatus: "proposed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got TransactionStream
			require.NoError(t, json.Unmarshal([]byte(tt.raw), &got))
			require.Equal(t, TransactionStreamType, got.Type)
			require.Equal(t, tt.expectedHash, got.Hash)
			require.Equal(t, tt.expectedStatus, got.Status)
			require.Equal(t, tt.expectedCTID, got.CTID)
			require.Equal(t, tt.expectedWarns, got.Warnings)
			require.Equal(t, tt.expectedTxType, got.Transaction["TransactionType"])
		})
	}

	t.Run("failed decode leaves existing receiver unchanged", func(t *testing.T) {
		existing := TransactionStream{
			Type:   TransactionStreamType,
			Status: "closed",
		}
		err := json.Unmarshal([]byte(`{"type":123}`), &existing)
		require.Error(t, err)
		require.Equal(t, "closed", existing.Status)
	})

	t.Run("null JSON leaves existing receiver unchanged", func(t *testing.T) {
		existing := TransactionStream{
			Type:   TransactionStreamType,
			Status: "closed",
		}
		require.NoError(t, json.Unmarshal([]byte(`null`), &existing))
		require.Equal(t, "closed", existing.Status)
	})
}

func TestOrderBookStreamUnmarshalJSON(t *testing.T) {
	raw := `{
		"type": "transaction",
		"status": "closed",
		"ctid": "C000000100000000",
		"engine_result": "tesSUCCESS",
		"validated": true,
		"transaction": {"TransactionType": "OfferCreate", "hash": "OBV1HASH"},
		"warnings": [{"id": 1001, "message": "load warning"}]
	}`
	var got OrderBookStream
	require.NoError(t, json.Unmarshal([]byte(raw), &got))
	require.Equal(t, TransactionStreamType, got.Type)
	require.Equal(t, "closed", got.Status)
	require.Equal(t, "C000000100000000", got.CTID)
	require.Equal(t, common.LedgerHash("OBV1HASH"), got.Hash)
	require.Equal(t, "OfferCreate", got.Transaction["TransactionType"])
	require.Equal(t, []ResponseWarning{{ID: 1001, Message: "load warning"}}, got.Warnings)

	require.NoError(t, json.Unmarshal([]byte(`null`), &got))
	require.Equal(t, common.LedgerHash("OBV1HASH"), got.Hash)
}

func TestTransactionStreamUnmarshalJSONNilEmbeddedPointer(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{
			name: "valid JSON object",
			raw:  `{"type":"transaction","status":"closed","hash":"AABB"}`,
		},
		{
			name: "null JSON",
			raw:  `null`,
		},
	}

	for _, tt := range tests {
		t.Run("TransactionStream/"+tt.name, func(t *testing.T) {
			wrapper := &struct {
				*TransactionStream
			}{}
			var err error
			require.NotPanics(t, func() {
				err = json.Unmarshal([]byte(tt.raw), wrapper)
			})
			var invalidErr *json.InvalidUnmarshalError
			require.ErrorAs(t, err, &invalidErr)
		})

		t.Run("OrderBookStream/"+tt.name, func(t *testing.T) {
			wrapper := &struct {
				*OrderBookStream
			}{}
			var err error
			require.NotPanics(t, func() {
				err = json.Unmarshal([]byte(tt.raw), wrapper)
			})
			var invalidErr *json.InvalidUnmarshalError
			require.ErrorAs(t, err, &invalidErr)
		})
	}
}

func TestTransactionStreamUnmarshalJSONDefinedTypeEmbedding(t *testing.T) {
	type Fields TransactionStream
	type wrapper struct {
		Fields
		Extra string `json:"extra"`
	}

	raw := `{
		"type": "transaction",
		"status": "closed",
		"hash": "AABB",
		"tx_json": {"TransactionType": "Payment"},
		"extra": "kept"
	}`

	var wrapped wrapper
	require.NoError(t, json.Unmarshal([]byte(raw), &wrapped))
	require.Equal(t, TransactionStreamType, wrapped.Type)
	require.Equal(t, "closed", wrapped.Status)
	require.Equal(t, common.LedgerHash("AABB"), wrapped.Hash)
	require.Equal(t, "Payment", wrapped.Transaction["TransactionType"])
	require.Equal(t, "kept", wrapped.Extra)

	var directTx TransactionStream
	require.NoError(t, json.Unmarshal([]byte(raw), &directTx))
	require.Equal(t, TransactionStreamType, directTx.Type)
	require.Equal(t, common.LedgerHash("AABB"), directTx.Hash)
	require.Equal(t, "Payment", directTx.Transaction["TransactionType"])

	var directOB OrderBookStream
	require.NoError(t, json.Unmarshal([]byte(raw), &directOB))
	require.Equal(t, TransactionStreamType, directOB.Type)
	require.Equal(t, common.LedgerHash("AABB"), directOB.Hash)
	require.Equal(t, "Payment", directOB.Transaction["TransactionType"])
}
