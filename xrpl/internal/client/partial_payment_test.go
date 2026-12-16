package client

import (
	"encoding/json"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl/queries/common"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/stretchr/testify/require"
)

func TestHasPartialPayment(t *testing.T) {
	iouAmount := map[string]any{"currency": "USD", "issuer": "rIssuer", "value": "100"}
	iouEquivalent := map[string]any{"currency": "USD", "issuer": "rIssuer", "value": "1e2"}
	iouPartial := map[string]any{"currency": "USD", "issuer": "rIssuer", "value": "50"}
	mptAmount := map[string]any{"mpt_issuance_id": "00000001" + "0000000000000000000000000000000000000000", "value": "100"}
	mptPartial := map[string]any{"mpt_issuance_id": "00000001" + "0000000000000000000000000000000000000000", "value": "80"}

	tests := []struct {
		name string
		tx   transaction.FlatTransaction
		meta any
		want bool
	}{
		{
			name: "positive XRP partial payment via Amount",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          "1000000",
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  "500000",
			},
			want: true,
		},
		{
			name: "positive XRP partial payment via DeliverMax with json.Number flags",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           json.Number("131072"),
				"DeliverMax":      "1000000",
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  "999999",
			},
			want: true,
		},
		{
			name: "positive unavailable delivered_amount",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          iouAmount,
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  "unavailable",
			},
			want: true,
		},
		{
			name: "positive IOU partial payment",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          iouAmount,
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  iouPartial,
			},
			want: true,
		},
		{
			name: "positive MPT partial payment",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          mptAmount,
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  mptPartial,
			},
			want: true,
		},
		{
			name: "positive with typed TxObjMeta and CurrencyAmount",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          types.XRPCurrencyAmount(1000),
			},
			meta: transaction.TxObjMeta{
				TransactionResult: "tesSUCCESS",
				DeliveredAmount:   "500",
			},
			want: true,
		},
		{
			name: "positive with transaction.PaymentTx named type",
			tx: transaction.FlatTransaction{
				"TransactionType": transaction.PaymentTx,
				"Flags":           transaction.TfPartialPayment,
				"DeliverMax":      "1000000",
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  "500000",
			},
			want: true,
		},
		{
			name: "positive with transaction.PaymentMetadata",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          "1000",
			},
			meta: (transaction.TxMetadataBuilder{
				TransactionResult: "tesSUCCESS",
				DeliveredAmount:   "500",
			}).AsPaymentMetadata(),
			want: true,
		},
		{
			name: "positive with pointer to transaction.PaymentMetadata",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          "1000",
			},
			meta: &transaction.PaymentMetadata{
				TxObjMeta: transaction.TxObjMeta{
					TransactionResult: "tesSUCCESS",
					DeliveredAmount:   "500",
				},
			},
			want: true,
		},
		{
			name: "typed-nil CurrencyAmount pointer does not panic",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          (*types.IssuedCurrencyAmount)(nil),
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  "500",
			},
			want: false,
		},
		{
			name: "non-partial payment without flag",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           uint32(0),
				"Amount":          "1000000",
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  "500000",
			},
			want: false,
		},
		{
			name: "equal XRP delivered_amount",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          "1000000",
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  "1000000",
			},
			want: false,
		},
		{
			name: "equal IOU delivered_amount with equivalent scientific notation",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          iouAmount,
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  iouEquivalent,
			},
			want: false,
		},
		{
			name: "equal MPT delivered_amount",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          mptAmount,
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  mptAmount,
			},
			want: false,
		},
		{
			name: "failed transaction does not warn even with delivered_amount",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          "1000000",
			},
			meta: map[string]any{
				"TransactionResult": "tecPATH_PARTIAL",
				"delivered_amount":  "0",
			},
			want: false,
		},
		{
			name: "non-payment transaction",
			tx: transaction.FlatTransaction{
				"TransactionType": "OfferCreate",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          "1000000",
			},
			meta: map[string]any{
				"TransactionResult": "tesSUCCESS",
				"delivered_amount":  "500",
			},
			want: false,
		},
		{
			name: "meta string unavailable returns false",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          "1000000",
			},
			meta: "unavailable",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, HasPartialPayment(tt.tx, tt.meta))
		})
	}

	t.Run("positive with explicit hex-encoded binary meta", func(t *testing.T) {
		metaBlob, err := binarycodec.Encode(map[string]any{
			"TransactionIndex":  uint32(0),
			"TransactionResult": "tesSUCCESS",
			"DeliveredAmount":   "500000",
			"AffectedNodes":     []any{},
		})
		require.NoError(t, err)
		tx := transaction.FlatTransaction{
			"TransactionType": "Payment",
			"Flags":           transaction.TfPartialPayment,
			"Amount":          "1000000",
		}
		require.True(t, HasPartialPayment(tx, metaBlob))
	})
}

func TestHasPartialPaymentInResponse(t *testing.T) {
	txBlob, err := binarycodec.Encode(map[string]any{
		"TransactionType": "Payment",
		"Account":         "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		"Destination":     "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe",
		"Amount":          "1000000",
		"Flags":           transaction.TfPartialPayment,
		"Fee":             "12",
		"Sequence":        uint32(1),
	})
	require.NoError(t, err)

	metaBlob, err := binarycodec.Encode(map[string]any{
		"TransactionIndex":  uint32(0),
		"TransactionResult": "tesSUCCESS",
		"DeliveredAmount":   "500000",
		"AffectedNodes":     []any{},
	})
	require.NoError(t, err)

	tests := []struct {
		name    string
		command string
		result  map[string]any
		want    bool
	}{
		{
			name:    "tx v2 partial payment",
			command: "tx",
			result: map[string]any{
				"validated": true,
				"tx_json": map[string]any{
					"TransactionType": "Payment",
					"Flags":           transaction.TfPartialPayment,
					"DeliverMax":      "1000",
				},
				"meta": map[string]any{
					"TransactionResult": "tesSUCCESS",
					"delivered_amount":  "500",
				},
			},
			want: true,
		},
		{
			name:    "tx v2 unvalidated still warns on partial payment",
			command: "tx",
			result: map[string]any{
				"validated": false,
				"tx_json": map[string]any{
					"TransactionType": "Payment",
					"Flags":           transaction.TfPartialPayment,
					"DeliverMax":      "1000",
				},
				"meta": map[string]any{
					"TransactionResult": "tesSUCCESS",
					"delivered_amount":  "500",
				},
			},
			want: true,
		},
		{
			name:    "tx v2 binary tx_blob and meta_blob is skipped by automatic scan",
			command: "tx",
			result: map[string]any{
				"validated": true,
				"tx_blob":   txBlob,
				"meta_blob": metaBlob,
			},
			want: false,
		},
		{
			name:    "account_tx binary entries are skipped by automatic scan",
			command: "account_tx",
			result: map[string]any{
				"transactions": []any{
					map[string]any{
						"validated": true,
						"tx_blob":   txBlob,
						"meta_blob": metaBlob,
					},
				},
			},
			want: false,
		},
		{
			name:    "tx v1 root transaction fields",
			command: "tx",
			result: map[string]any{
				"TransactionType": "Payment",
				"Flags":           transaction.TfPartialPayment,
				"Amount":          "1000",
				"validated":       true,
				"meta": map[string]any{
					"TransactionResult": "tesSUCCESS",
					"delivered_amount":  "250",
				},
			},
			want: true,
		},
		{
			name:    "transaction_entry v2 meta partial payment",
			command: "transaction_entry",
			result: map[string]any{
				"validated": true,
				"tx_json": map[string]any{
					"TransactionType": "Payment",
					"Flags":           transaction.TfPartialPayment,
					"DeliverMax":      "1000",
				},
				"meta": map[string]any{
					"TransactionResult": "tesSUCCESS",
					"delivered_amount":  "400",
				},
			},
			want: true,
		},
		{
			name:    "transaction_entry v1 metadata partial payment",
			command: "transaction_entry",
			result: map[string]any{
				"validated": true,
				"tx_json": map[string]any{
					"TransactionType": "Payment",
					"Flags":           transaction.TfPartialPayment,
					"Amount":          "1000",
				},
				"metadata": map[string]any{
					"TransactionResult": "tesSUCCESS",
					"delivered_amount":  "400",
				},
			},
			want: true,
		},
		{
			name:    "account_tx with one partial payment among normal transactions",
			command: "account_tx",
			result: map[string]any{
				"transactions": []any{
					map[string]any{
						"validated": true,
						"tx_json": map[string]any{
							"TransactionType": "Payment",
							"Flags":           uint32(0),
							"Amount":          "1000",
						},
						"meta": map[string]any{
							"TransactionResult": "tesSUCCESS",
							"delivered_amount":  "1000",
						},
					},
					map[string]any{
						"validated": true,
						"tx_json": map[string]any{
							"TransactionType": "Payment",
							"Flags":           transaction.TfPartialPayment,
							"Amount":          "1000",
						},
						"meta": map[string]any{
							"TransactionResult": "tesSUCCESS",
							"delivered_amount":  "100",
						},
					},
				},
			},
			want: true,
		},
		{
			name:    "unrelated command is ignored",
			command: "account_info",
			result: map[string]any{
				"tx_json": map[string]any{
					"TransactionType": "Payment",
					"Flags":           transaction.TfPartialPayment,
					"Amount":          "1000",
				},
				"meta": map[string]any{
					"delivered_amount": "100",
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, HasPartialPaymentInResponse(tt.command, tt.result))
		})
	}
}

func TestAppendPartialPaymentWarning(t *testing.T) {
	partialResult := map[string]any{
		"validated": true,
		"tx_json": map[string]any{
			"TransactionType": "Payment",
			"Flags":           transaction.TfPartialPayment,
			"DeliverMax":      "1000",
		},
		"meta": map[string]any{
			"TransactionResult": "tesSUCCESS",
			"delivered_amount":  "500",
		},
	}

	t.Run("appends partial payment warning alongside Clio ID 2001 warning", func(t *testing.T) {
		clioWarning := common.ResponseWarning{
			ID:      PartialPaymentWarningID,
			Message: "This is a clio server. clio only serves validated data.",
		}
		got := AppendPartialPaymentWarning("tx", partialResult, []common.ResponseWarning{clioWarning})
		require.Equal(t, []common.ResponseWarning{
			clioWarning,
			{ID: PartialPaymentWarningID, Message: PartialPaymentWarningMessage},
		}, got)
	})

	t.Run("does not duplicate identical partial payment warning", func(t *testing.T) {
		existing := []common.ResponseWarning{
			{ID: PartialPaymentWarningID, Message: PartialPaymentWarningMessage},
		}
		got := AppendPartialPaymentWarning("tx", partialResult, existing)
		require.Equal(t, existing, got)
	})
}
