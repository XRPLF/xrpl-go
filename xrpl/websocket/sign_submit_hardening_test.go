package websocket

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	transactiontypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/XRPLF/xrpl-go/xrpl/websocket/testutil"
	wstypes "github.com/XRPLF/xrpl-go/xrpl/websocket/types"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

func TestClientSubmitOptionsAndCallerOwnership(t *testing.T) {
	signer, err := wallet.FromSeed("sEdSuqBPSQaood2DmNYVkwWTn1oQTj2", "")
	require.NoError(t, err)

	signedTx := func() transaction.FlatTransaction {
		return transaction.FlatTransaction{
			"TransactionType":    "Payment",
			"Account":            signer.ClassicAddress.String(),
			"Destination":        "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
			"Amount":             "1",
			"Fee":                "10",
			"Sequence":           uint32(1),
			"LastLedgerSequence": uint32(20),
			"SigningPubKey":      signer.PublicKey,
			"TxnSignature":       "AABBCC",
		}
	}

	tests := []struct {
		name         string
		tx           transaction.FlatTransaction
		opts         *wstypes.SubmitOptions
		wantFailHard bool
	}{
		{name: "nil options disable autofill", tx: signedTx(), opts: nil},
		{name: "zero options disable autofill", tx: signedTx(), opts: &wstypes.SubmitOptions{}},
		{
			name: "enabled autofill signs unsigned transaction",
			tx: transaction.FlatTransaction{
				"TransactionType":    "Payment",
				"Account":            signer.ClassicAddress.String(),
				"Destination":        "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
				"Amount":             "1",
				"Fee":                "10",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(20),
			},
			opts: &wstypes.SubmitOptions{Autofill: true, Wallet: &signer},
		},
		{
			name: "Batch autofill does not mutate nested caller maps",
			tx: transaction.FlatTransaction{
				"TransactionType":    "Batch",
				"Account":            signer.ClassicAddress.String(),
				"Flags":              uint32(0x00010000),
				"Fee":                "40",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(20),
				"RawTransactions": []map[string]any{
					{"RawTransaction": map[string]any{
						"TransactionType": "Payment",
						"Account":         signer.ClassicAddress.String(),
						"Destination":     "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
						"Amount":          "1",
						"Flags":           uint32(0x40000000),
						"Sequence":        uint32(2),
					}},
					{"RawTransaction": map[string]any{
						"TransactionType": "Payment",
						"Account":         signer.ClassicAddress.String(),
						"Destination":     "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
						"Amount":          "2",
						"Flags":           uint32(0x40000000),
						"Sequence":        uint32(3),
					}},
				},
			},
			opts: &wstypes.SubmitOptions{Autofill: true, Wallet: &signer},
		},
		{
			name: "AccountDelete forces fail_hard",
			tx: transaction.FlatTransaction{
				"TransactionType":    "AccountDelete",
				"Account":            signer.ClassicAddress.String(),
				"Destination":        "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
				"Fee":                "2000000",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(20),
				"SigningPubKey":      signer.PublicKey,
				"TxnSignature":       "AABBCC",
			},
			opts:         nil,
			wantFailHard: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := clientinternal.CloneTransaction(tt.tx)
			cl, seen, cleanup := setupWSSubmitCapture(t)
			defer cleanup()

			response, err := cl.SubmitTx(tt.tx, tt.opts)
			require.NoError(t, err)
			require.Equal(t, "tesSUCCESS", response.EngineResult)
			require.Equal(t, original, map[string]any(tt.tx), "submission must not mutate the caller's map")
			request := <-seen
			require.Equal(t, "submit", request["command"])
			require.Equal(t, tt.wantFailHard, request["fail_hard"] == true)
		})
	}
}

func TestClientSubmitRejectsInvalidSignedForms(t *testing.T) {
	cl := NewClient(*NewClientConfig())
	tests := []struct {
		name    string
		tx      transaction.FlatTransaction
		wantErr error
	}{
		{name: "partial single-sign", tx: transaction.FlatTransaction{"TransactionType": "Payment", "SigningPubKey": "AABB"}, wantErr: ErrInvalidSignedTransaction},
		{name: "malformed multisign", tx: transaction.FlatTransaction{"TransactionType": "Payment", "Signers": []any{"invalid"}}, wantErr: ErrInvalidSignedTransaction},
		{name: "inner Batch cannot be submitted", tx: transaction.FlatTransaction{"TransactionType": "Payment", "Flags": uint32(0x40000000), "SigningPubKey": ""}, wantErr: ErrInvalidSignedTransaction},
		{name: "EnableAmendment cannot be submitted", tx: transaction.FlatTransaction{"TransactionType": transaction.EnableAmendmentTx.String(), "SigningPubKey": ""}, wantErr: ErrPseudoTransactionNotSubmittable},
		{name: "SetFee cannot be submitted", tx: transaction.FlatTransaction{"TransactionType": transaction.SetFeeTx.String(), "SigningPubKey": ""}, wantErr: ErrPseudoTransactionNotSubmittable},
		{name: "UNLModify cannot be submitted", tx: transaction.FlatTransaction{"TransactionType": transaction.UNLModifyTx.String(), "SigningPubKey": ""}, wantErr: ErrPseudoTransactionNotSubmittable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NotPanics(t, func() {
				_, err := cl.SubmitTx(tt.tx, nil)
				require.ErrorIs(t, err, tt.wantErr)
			})
		})
	}
}

func TestClientSubmitAndWaitNilOptions(t *testing.T) {
	cl := NewClient(*NewClientConfig())
	unsigned := transaction.FlatTransaction{"TransactionType": "Payment"}
	require.NotPanics(t, func() {
		_, err := cl.SubmitTxAndWait(unsigned, nil)
		require.ErrorIs(t, err, ErrMissingWallet)
	})
}

func TestClientSubmitNormalizesDeliverMaxOnCopy(t *testing.T) {
	signer, err := wallet.FromSeed("sEdSuqBPSQaood2DmNYVkwWTn1oQTj2", "")
	require.NoError(t, err)

	deliverMax := map[string]any{
		"currency": "USD",
		"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		"value":    "1",
	}
	tx := transaction.FlatTransaction{
		"TransactionType":    "Payment",
		"Account":            signer.ClassicAddress.String(),
		"Destination":        "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
		"DeliverMax":         deliverMax,
		"Fee":                "10",
		"Sequence":           uint32(1),
		"LastLedgerSequence": uint32(20),
	}
	original := clientinternal.CloneTransaction(tx)
	cl, seen, cleanup := setupWSSubmitCapture(t)
	defer cleanup()

	_, err = cl.SubmitTx(tx, &wstypes.SubmitOptions{Wallet: &signer})
	require.NoError(t, err)
	require.Equal(t, original, map[string]any(tx))

	request := <-seen
	txBlob := request["tx_blob"].(string)
	encoded, err := binarycodec.Decode(txBlob)
	require.NoError(t, err)
	require.Contains(t, encoded, "Amount")
	require.NotContains(t, encoded, "DeliverMax")
}

func TestClientPaymentAmountAliasMatrix(t *testing.T) {
	issued := map[string]any{
		"currency": "USD",
		"issuer":   "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
		"value":    "1",
	}
	tests := []struct {
		name        string
		tx          transaction.FlatTransaction
		expectedErr error
	}{
		{
			name: "DeliverMax becomes Amount",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment", "Account": "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"DeliverMax": issued, "Sequence": uint32(1), "Fee": "10", "LastLedgerSequence": uint32(20),
			},
		},
		{
			name: "matching complex values do not panic",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment", "Account": "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"Amount": issued, "DeliverMax": map[string]any{
					"currency": "USD", "issuer": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh", "value": "1",
				}, "Sequence": uint32(1), "Fee": "10", "LastLedgerSequence": uint32(20),
			},
		},
		{
			name: "conflicting values fail without mutation",
			tx: transaction.FlatTransaction{
				"TransactionType": "Payment", "Account": "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"Amount": "1", "DeliverMax": "2", "Sequence": uint32(1), "Fee": "10", "LastLedgerSequence": uint32(20),
			},
			expectedErr: ErrAmountAndDeliverMaxMustBeIdentical,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := clientinternal.CloneTransaction(tt.tx)
			cl, cleanup := setupTestClientForAutofill(t, nil)
			defer cleanup()
			require.NotPanics(t, func() {
				err := cl.Autofill(&tt.tx)
				if tt.expectedErr != nil {
					require.ErrorIs(t, err, tt.expectedErr)
					require.Equal(t, original, map[string]any(tt.tx))
					return
				}
				require.NoError(t, err)
				require.Equal(t, issued, tt.tx["Amount"])
				require.NotContains(t, tt.tx, "DeliverMax")
			})
		})
	}
}

func TestClientAutofillNormalizesTypedAccount(t *testing.T) {
	const account = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
	tx := transaction.FlatTransaction{
		"TransactionType":    transaction.AccountSetTx,
		"Account":            transactiontypes.Address(account),
		"Fee":                "10",
		"LastLedgerSequence": uint32(20),
	}
	cl, cleanup := setupTestClientForAutofill(t, []map[string]any{{
		"id": 1,
		"result": map[string]any{
			"account_data": map[string]any{"Sequence": uint32(42)},
		},
	}})
	defer cleanup()

	err := cl.Autofill(&tx)
	require.NotErrorIs(t, err, ErrMissingAccountInTransaction)
	require.NoError(t, err)
	require.IsType(t, "", tx["Account"])
	require.Equal(t, account, tx["Account"])
	require.Equal(t, uint32(42), tx["Sequence"])
}

func TestClientAutofillAccountDeleteChecksBlockers(t *testing.T) {
	const account = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
	tx := transaction.FlatTransaction{
		"TransactionType":    transaction.AccountDeleteTx,
		"Account":            transactiontypes.Address(account),
		"Destination":        "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
		"Fee":                "2000000",
		"Sequence":           uint32(1),
		"LastLedgerSequence": uint32(20),
	}
	original := clientinternal.CloneTransaction(tx)
	cl, cleanup := setupTestClientForAutofill(t, []map[string]any{{
		"id": 1,
		"result": map[string]any{
			"account":         account,
			"account_objects": []any{map[string]any{"LedgerEntryType": "Escrow"}},
			"ledger_index":    1,
			"validated":       true,
		},
	}})
	defer cleanup()

	err := cl.Autofill(&tx)
	require.NotErrorIs(t, err, ErrMissingAccountInTransaction)
	require.ErrorIs(t, err, ErrAccountCannotBeDeleted)
	require.Equal(t, original, map[string]any(tx), "failed autofill must not mutate the caller's map")
}

func TestClientAutofillRawTransactionsRejectsNullSigningFields(t *testing.T) {
	tests := []struct {
		name        string
		field       string
		expectedErr error
	}{
		{name: "null Fee", field: "Fee", expectedErr: transactiontypes.ErrBatchInnerTransactionInvalid},
		{name: "null SigningPubKey", field: "SigningPubKey", expectedErr: ErrSigningPubKeyFieldMustBeEmpty},
		{name: "null LastLedgerSequence", field: "LastLedgerSequence", expectedErr: transactiontypes.ErrBatchInnerTransactionInvalid},
		{name: "null TxnSignature", field: "TxnSignature", expectedErr: ErrTxnSignatureFieldMustBeEmpty},
		{name: "null Signers", field: "Signers", expectedErr: ErrSignersFieldMustBeEmpty},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validInner := map[string]any{
				"TransactionType": "Payment",
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
			}
			inner := map[string]any{
				"TransactionType": "Payment",
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
				tt.field:          nil,
			}
			tx := transaction.FlatTransaction{
				"TransactionType": "Batch",
				"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"RawTransactions": []map[string]any{
					{"RawTransaction": inner},
					{"RawTransaction": validInner},
				},
			}
			cl, cleanup := setupTestClientForAutofill(t, nil)
			defer cleanup()
			require.ErrorIs(t, cl.autofillRawTransactions(context.Background(), &tx), tt.expectedErr)
		})
	}
}

func TestClientAutofillMultisignedFee(t *testing.T) {
	serverInfo := map[string]any{
		"id": 1,
		"result": map[string]any{
			"info": map[string]any{
				"validated_ledger": map[string]any{"base_fee_xrp": float32(0.00001)},
				"load_factor":      float32(1),
			},
		},
	}
	tests := []struct {
		name      string
		txType    transaction.TxType
		fee       any
		responses []map[string]any
		expected  string
	}{
		{name: "preserves supplied confidential fee", txType: transaction.ConfidentialMPTSendTx, fee: "99", expected: "99"},
		{name: "calculates missing fee once", txType: transaction.PaymentTx, responses: []map[string]any{serverInfo}, expected: "30"},
		{name: "confidential multiplier and signers", txType: transaction.ConfidentialMPTSendTx, responses: []map[string]any{serverInfo}, expected: "120"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := transaction.FlatTransaction{
				"TransactionType":    tt.txType,
				"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(20),
			}
			if tt.fee != nil {
				tx["Fee"] = tt.fee
			}
			cl, cleanup := setupTestClientForAutofill(t, tt.responses)
			defer cleanup()
			cl.cfg.feeCushion = 1

			require.NoError(t, cl.AutofillMultisigned(&tx, 2))
			require.Equal(t, tt.expected, tx["Fee"])
		})
	}

	t.Run("fee failure is atomic", func(t *testing.T) {
		tx := transaction.FlatTransaction{
			"TransactionType":    "Payment",
			"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
			"Sequence":           uint32(1),
			"LastLedgerSequence": uint32(20),
		}
		original := clientinternal.CloneTransaction(tx)
		cl, cleanup := setupTestClientForAutofill(t, []map[string]any{{
			"id": 1,
			"result": map[string]any{
				"info": map[string]any{
					"validated_ledger": map[string]any{},
				},
			},
		}})
		defer cleanup()

		require.ErrorIs(t, cl.AutofillMultisigned(&tx, 2), ErrCouldNotGetBaseFeeXrp)
		require.Equal(t, original, map[string]any(tx))
	})
}

func TestClientAutofillMultisignedSponsorAndBatch(t *testing.T) {
	serverInfo := map[string]any{
		"id": 1,
		"result": map[string]any{
			"info": map[string]any{
				"validated_ledger": map[string]any{"base_fee_xrp": float32(0.00001)},
				"load_factor":      float32(1),
			},
		},
	}
	tests := []struct {
		name     string
		tx       transaction.FlatTransaction
		nSigners uint64
		expected string
	}{
		{
			name: "zero signers uses single-sign fee",
			tx: transaction.FlatTransaction{
				"TransactionType":    transaction.PaymentTx,
				"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(20),
			},
			nSigners: 0,
			expected: "10",
		},
		{
			name: "multisigned sponsor adds fee for sponsor signers",
			tx: transaction.FlatTransaction{
				"TransactionType":    transaction.PaymentTx,
				"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"Sponsor":            "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				"SponsorFlags":       transactiontypes.SpfSponsorFee,
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(20),
			},
			nSigners: 3,
			expected: "40",
		},
		{
			name: "multisigned account and multisigned sponsor combine",
			tx: transaction.FlatTransaction{
				"TransactionType":    transaction.PaymentTx,
				"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"Sponsor":            "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				"SponsorFlags":       transactiontypes.SpfSponsorFee,
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(20),
			},
			nSigners: 2 + 3,
			expected: "60",
		},
		{
			name: "Batch with batch signers and multisigned outer sponsor preserves inner LastLedgerSequence",
			tx: transaction.FlatTransaction{
				"TransactionType":    transaction.BatchTx,
				"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
				"Sponsor":            "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59",
				"SponsorFlags":       transactiontypes.SpfSponsorFee,
				"Sequence":           uint32(1),
				"LastLedgerSequence": uint32(20),
				"RawTransactions": []map[string]any{
					{
						"RawTransaction": map[string]any{
							"TransactionType":    "Payment",
							"Account":            "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
							"Flags":              transactiontypes.TfInnerBatchTxn,
							"Sequence":           uint32(2),
							"LastLedgerSequence": uint32(1000),
						},
					},
					{
						"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         "rLNaPoKeeBjZe2qs6x52yVPZpZ8td4dc6w",
							"Flags":           transactiontypes.TfInnerBatchTxn,
							"Sequence":        uint32(3),
						},
					},
				},
			},
			nSigners: 1 + 2,
			expected: "70",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl, cleanup := setupTestClientForAutofill(t, []map[string]any{serverInfo})
			defer cleanup()
			cl.cfg.feeCushion = 1

			require.NoError(t, cl.AutofillMultisigned(&tt.tx, tt.nSigners))
			require.Equal(t, tt.expected, tt.tx["Fee"])
			if rawTxs, ok := tt.tx["RawTransactions"].([]map[string]any); ok {
				firstInner := rawTxs[0]["RawTransaction"].(map[string]any)
				secondInner := rawTxs[1]["RawTransaction"].(map[string]any)
				require.Equal(t, uint32(1000), firstInner["LastLedgerSequence"])
				require.NotContains(t, secondInner, "LastLedgerSequence")
			}
		})
	}
}

func TestClientFeeParity(t *testing.T) {
	serverInfo := map[string]any{
		"id": 1,
		"result": map[string]any{
			"info": map[string]any{
				"validated_ledger": map[string]any{"base_fee_xrp": float32(0.00001)},
				"load_factor":      float32(1),
			},
		},
	}
	halfDropServerInfo := map[string]any{
		"id": 1,
		"result": map[string]any{
			"info": map[string]any{
				"validated_ledger": map[string]any{"base_fee_xrp": float32(0.000001)},
				"load_factor":      float32(10),
			},
		},
	}
	fractionalLoadServerInfo := map[string]any{
		"id": 1,
		"result": map[string]any{
			"info": map[string]any{
				"validated_ledger": map[string]any{"base_fee_xrp": float32(0.00001)},
				"load_factor":      float32(1.24),
			},
		},
	}
	highLoadServerInfo := map[string]any{
		"id": 1,
		"result": map[string]any{
			"info": map[string]any{
				"validated_ledger": map[string]any{"base_fee_xrp": float32(1)},
				"load_factor":      float32(1000),
			},
		},
	}
	tests := []struct {
		name               string
		txType             string
		fulfillment        string
		fulfillmentPresent bool
		nSigners           uint64
		cushion            float64
		maxFeeXRP          string
		responses          []map[string]any
		expected           string
	}{
		{name: "single sign base fee", txType: "Payment", cushion: 1, responses: []map[string]any{serverInfo}, expected: "10"},
		{name: "half drop rounds upward", txType: "Payment", cushion: 1.05, responses: []map[string]any{halfDropServerInfo}, expected: "11"},
		{name: "maximum fee uses exact decimal", txType: "Payment", cushion: 1, maxFeeXRP: "0.123456", responses: []map[string]any{highLoadServerInfo}, expected: "123456"},
		{name: "one multisigner", txType: "Payment", nSigners: 1, cushion: 1, responses: []map[string]any{serverInfo}, expected: "20"},
		{name: "two multisigners", txType: "Payment", nSigners: 2, cushion: 1, responses: []map[string]any{serverInfo}, expected: "30"},
		{name: "confidential MPT base fee", txType: transaction.ConfidentialMPTSendTx.String(), cushion: 1, responses: []map[string]any{serverInfo}, expected: "100"},
		{name: "confidential MPT applies multiplier before rounding", txType: transaction.ConfidentialMPTSendTx.String(), cushion: 1.05, responses: []map[string]any{halfDropServerInfo}, expected: "105"},
		{name: "confidential MPT does not amplify a rounded down drop", txType: transaction.ConfidentialMPTSendTx.String(), cushion: 1, responses: []map[string]any{fractionalLoadServerInfo}, expected: "124"},
		{name: "confidential MPT with signers on a fractional network fee", txType: transaction.ConfidentialMPTSendTx.String(), nSigners: 2, cushion: 1, responses: []map[string]any{fractionalLoadServerInfo}, expected: "149"},
		{name: "fractional network fee rounds once", txType: "Payment", cushion: 1, responses: []map[string]any{fractionalLoadServerInfo}, expected: "12"},
		{name: "signers do not amplify a rounded down drop", txType: "Payment", nSigners: 2, cushion: 1, responses: []map[string]any{fractionalLoadServerInfo}, expected: "37"},
		{name: "confidential MPT honors maximum fee", txType: transaction.ConfidentialMPTSendTx.String(), cushion: 1, maxFeeXRP: "0.123456", responses: []map[string]any{highLoadServerInfo}, expected: "123456"},
		{name: "confidential MPT caps after signer surcharges", txType: transaction.ConfidentialMPTSendTx.String(), nSigners: 2, cushion: 1, maxFeeXRP: "0.00011", responses: []map[string]any{serverInfo}, expected: "110"},
		{name: "EscrowFinish absent fulfillment", txType: "EscrowFinish", cushion: 1, responses: []map[string]any{serverInfo}, expected: "10"},
		{name: "EscrowFinish empty fulfillment", txType: "EscrowFinish", fulfillmentPresent: true, cushion: 1, responses: []map[string]any{serverInfo}, expected: "330"},
		{name: "EscrowFinish below 16-byte fee step", txType: "EscrowFinish", fulfillment: "A0028000", fulfillmentPresent: true, cushion: 1, responses: []map[string]any{serverInfo}, expected: "330"},
		{name: "EscrowFinish at 16-byte fee step", txType: "EscrowFinish", fulfillment: "00000000000000000000000000000000", fulfillmentPresent: true, cushion: 1, responses: []map[string]any{serverInfo}, expected: "340"},
		{name: "VaultCreate base fee", txType: "VaultCreate", cushion: 1, responses: []map[string]any{serverInfo}, expected: "10"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl, cleanup := setupTestClient(t, tt.responses)
			defer cleanup()
			cl.cfg.feeCushion = tt.cushion
			if tt.maxFeeXRP != "" {
				cl.cfg.maxFeeXRP = tt.maxFeeXRP
			}
			tx := transaction.FlatTransaction{"TransactionType": tt.txType}
			if tt.fulfillmentPresent {
				tx["Fulfillment"] = tt.fulfillment
			}
			require.NoError(t, cl.calculateFeePerTransactionType(context.Background(), &tx, tt.nSigners))
			require.Equal(t, tt.expected, tx["Fee"])
		})
	}
}

func TestClientCalculateBatchFeesIncludesConfidentialMultiplier(t *testing.T) {
	serverInfo := map[string]any{
		"result": map[string]any{
			"info": map[string]any{
				"validated_ledger": map[string]any{"base_fee_xrp": float32(0.00001)},
				"load_factor":      float32(1),
			},
		},
	}
	tx := transaction.FlatTransaction{
		"TransactionType": transaction.BatchTx,
		"RawTransactions": []map[string]any{
			{"RawTransaction": map[string]any{"TransactionType": transaction.ConfidentialMPTSendTx}},
			{"RawTransaction": map[string]any{"TransactionType": transaction.PaymentTx}},
		},
	}
	// One fee fetch answers the Batch and both inner transactions.
	responses := make([]map[string]any, 1)
	for i := range responses {
		responses[i] = clientinternal.CloneTransaction(serverInfo)
		responses[i]["id"] = i + 1
	}
	cl, cleanup := setupTestClient(t, responses)
	defer cleanup()
	cl.cfg.feeCushion = 1

	require.NoError(t, cl.calculateFeePerTransactionType(context.Background(), &tx, 0))
	require.Equal(t, "130", tx["Fee"])
	rawTransactions := tx["RawTransactions"].([]map[string]any)
	require.NotContains(t, rawTransactions[0]["RawTransaction"].(map[string]any), "Fee")
	require.NotContains(t, rawTransactions[1]["RawTransaction"].(map[string]any), "Fee")
}

func TestClientSubmitTxBlobWorkerUsesDecodedTransaction(t *testing.T) {
	cl, seen, cleanup := setupWSSubmitCapture(t)
	defer cleanup()
	tx := map[string]any{
		"TransactionType": "Payment",
		"SigningPubKey":   "AABB",
		"TxnSignature":    "CCDD",
	}

	response, err := cl.submitTxBlob(context.Background(), "not-hex", tx, false)
	require.NoError(t, err)
	require.Equal(t, "tesSUCCESS", response.EngineResult)
	<-seen
}

func TestClientSubmitTxBlobStructuralPreflight(t *testing.T) {
	partialBlob, err := binarycodec.Encode(map[string]any{
		"TransactionType": "Payment",
		"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
		"SigningPubKey":   "AABB",
	})
	require.NoError(t, err)
	cl := NewClient(*NewClientConfig())
	require.NotPanics(t, func() {
		_, err := cl.SubmitTxBlob(partialBlob, false)
		require.ErrorIs(t, err, ErrInvalidSignedTransaction)
	})

	signer, err := wallet.FromSeed("sEdSuqBPSQaood2DmNYVkwWTn1oQTj2", "")
	require.NoError(t, err)
	multisignedBlob, _, err := signer.Multisign(map[string]any{
		"TransactionType": "Payment",
		"Account":         signer.ClassicAddress.String(),
		"Destination":     "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
		"Amount":          "1",
		"Fee":             "20",
		"Sequence":        uint32(1),
	})
	require.NoError(t, err)
	cl, seen, cleanup := setupWSSubmitCapture(t)
	defer cleanup()
	_, err = cl.SubmitTxBlob(multisignedBlob, false)
	require.NoError(t, err)
	<-seen
}

func TestClientSubmitMultisignedStructuralPreflight(t *testing.T) {
	signer, err := wallet.FromSeed("sEdSuqBPSQaood2DmNYVkwWTn1oQTj2", "")
	require.NoError(t, err)
	blob, _, err := signer.Multisign(map[string]any{
		"TransactionType": "Payment",
		"Account":         signer.ClassicAddress.String(),
		"Destination":     "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
		"Amount":          "1",
		"Fee":             "20",
		"Sequence":        uint32(1),
	})
	require.NoError(t, err)
	cl, seen, cleanup := setupWSSubmitCapture(t)
	defer cleanup()

	response, err := cl.SubmitMultisigned(blob, false)
	require.NoError(t, err)
	require.Equal(t, "tesSUCCESS", response.EngineResult)
	<-seen

	singleSignedBlob, _, err := signer.Sign(map[string]any{
		"TransactionType": "Payment",
		"Account":         signer.ClassicAddress.String(),
		"Destination":     "rU6K7V3Po4snVhBBaU29sesqs2qTQJWDw1",
		"Amount":          "1",
		"Fee":             "10",
		"Sequence":        uint32(1),
	})
	require.NoError(t, err)
	_, err = cl.SubmitMultisigned(singleSignedBlob, false)
	require.ErrorIs(t, err, ErrTransactionNotMultisigned)
	require.ErrorIs(t, err, ErrSignerDataIsEmpty)

	require.NotPanics(t, func() {
		_, err := cl.SubmitMultisigned("malformed", false)
		require.Error(t, err)
	})
}

func setupWSSubmitCapture(t *testing.T) (*Client, <-chan map[string]any, func()) {
	t.Helper()
	seen := make(chan map[string]any, 4)
	mock := &testutil.MockWebSocketServer{}
	server := mock.TestWebSocketServer(func(conn *websocket.Conn) {
		for {
			_, payload, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var request map[string]any
			if err := json.Unmarshal(payload, &request); err != nil {
				return
			}
			seen <- request
			response := map[string]any{
				"id": request["id"],
				"result": map[string]any{
					"engine_result":         "tesSUCCESS",
					"engine_result_code":    0,
					"engine_result_message": "The transaction was applied.",
				},
				"status": "success",
				"type":   "response",
			}
			if err := conn.WriteJSON(response); err != nil {
				return
			}
		}
	})

	url, err := testutil.ConvertHTTPToWS(server.URL)
	require.NoError(t, err)
	cl := NewClient(NewClientConfig().WithHost(url).WithTimeout(time.Second))
	setTrustedTestNetworkIdentity(cl, 0)
	require.NoError(t, cl.Connect())

	cleanup := func() {
		cl.Disconnect()
		server.Close()
	}
	return cl, seen, cleanup
}

func TestClientAutofillNormalizesSponsorAddresses(t *testing.T) {
	for _, field := range []string{"Sponsor", "Sponsee", "CounterpartySponsor"} {
		t.Run(field, func(t *testing.T) {
			tx := transaction.FlatTransaction{
				"TransactionType":    transaction.AccountSetTx,
				"Account":            "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
				"Fee":                "10",
				"LastLedgerSequence": uint32(20),
				field:                "X7AcgcsBL6XDcUb289X4mJ8djcdyKaB5hJDWMArnXr61cqZ",
			}
			cl, cleanup := setupTestClientForAutofill(t, []map[string]any{{
				"id": 1, "result": map[string]any{"account_data": map[string]any{"Sequence": uint32(42)}},
			}})
			defer cleanup()
			require.NoError(t, cl.Autofill(&tx))
			require.Equal(t, "r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59", tx[field])
		})
	}
}

func TestClientSubmitLoanSetCounterpartySignatureGuard(t *testing.T) {
	broker, err := wallet.FromSeed("sEdSuqBPSQaood2DmNYVkwWTn1oQTj2", "")
	require.NoError(t, err)
	brokerSigner, err := wallet.FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)
	borrower, err := wallet.FromSeed("sEd7HmQFsoyj5TAm6d98gytM9LJA1MF", "")
	require.NoError(t, err)
	borrowerSigner, err := wallet.FromSeed("sEdTCFHBquP36KursdZ17ZiuZenJZHg", "")
	require.NoError(t, err)

	baseLoanSet := func() transaction.FlatTransaction {
		return transaction.FlatTransaction{
			"TransactionType":    "LoanSet",
			"Account":            broker.ClassicAddress.String(),
			"Counterparty":       borrower.ClassicAddress.String(),
			"LoanBrokerID":       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
			"PrincipalRequested": "5000000",
			"Fee":                "24",
			"Sequence":           uint32(1),
			"LastLedgerSequence": uint32(20),
		}
	}

	brokerBlob, _, err := broker.Sign(baseLoanSet())
	require.NoError(t, err)
	brokerMultisigBlob, _, err := brokerSigner.Multisign(baseLoanSet())
	require.NoError(t, err)

	t.Run("rejects standalone LoanSet without CounterpartySignature across submit paths", func(t *testing.T) {
		cl, seen, cleanup := setupWSSubmitCapture(t)
		defer cleanup()

		_, err := cl.SubmitTxBlob(brokerBlob, false)
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		_, err = cl.SubmitTx(baseLoanSet(), &wstypes.SubmitOptions{Wallet: &broker})
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		_, err = cl.SubmitTxAndWait(baseLoanSet(), &wstypes.SubmitOptions{Wallet: &broker})
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		_, err = cl.SubmitTxBlobAndWait(brokerBlob, false)
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		_, err = cl.SubmitMultisigned(brokerMultisigBlob, false)
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		require.Empty(t, seen)
	})

	t.Run("rejects map LoanSet before network access, autofill, signing, or encoding", func(t *testing.T) {
		coldClient := NewClient(NewClientConfig().WithHost("ws://127.0.0.1:1").WithTimeout(time.Second))
		unsignedNoSeq := baseLoanSet()
		delete(unsignedNoSeq, "Sequence")

		for _, autofill := range []bool{false, true} {
			_, err := coldClient.SubmitTx(unsignedNoSeq, &wstypes.SubmitOptions{Wallet: &broker, Autofill: autofill})
			require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

			_, err = coldClient.SubmitTxAndWait(unsignedNoSeq, &wstypes.SubmitOptions{Wallet: &broker, Autofill: autofill})
			require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)
		}

		cl, seen, cleanup := setupWSSubmitCapture(t)
		defer cleanup()
		_, err := cl.SubmitTx(unsignedNoSeq, &wstypes.SubmitOptions{Wallet: &broker, Autofill: true})
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		nilCS := baseLoanSet()
		nilCS["CounterpartySignature"] = nil
		_, err = cl.SubmitTx(nilCS, &wstypes.SubmitOptions{Wallet: &broker})
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		badCS := baseLoanSet()
		badCS["CounterpartySignature"] = "bad"
		_, err = cl.SubmitTx(badCS, &wstypes.SubmitOptions{Wallet: &broker})
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)
		require.ErrorIs(t, err, ErrInvalidSignedTransaction)

		require.Empty(t, seen)
	})

	t.Run("accepts standalone LoanSet with CounterpartySignature", func(t *testing.T) {
		cl, seen, cleanup := setupWSSubmitCapture(t)
		defer cleanup()

		_, signedBlob, _, err := wallet.SignLoanSetByCounterpartyBlob(borrower, brokerBlob, nil)
		require.NoError(t, err)
		_, err = cl.SubmitTxBlob(signedBlob, false)
		require.NoError(t, err)
		req0 := <-seen
		require.Equal(t, "submit", req0["command"])
		require.Equal(t, signedBlob, req0["tx_blob"])

		_, multisignedBlob, _, err := wallet.SignLoanSetByCounterpartyBlob(borrowerSigner, brokerMultisigBlob, &wallet.SignLoanSetByCounterpartyOptions{Multisign: true})
		require.NoError(t, err)
		_, err = cl.SubmitMultisigned(multisignedBlob, false)
		require.NoError(t, err)
		req1 := <-seen
		require.Equal(t, "submit_multisigned", req1["command"])
		txJSON := req1["tx_json"].(map[string]any)
		require.Equal(t, "LoanSet", txJSON["TransactionType"])
		require.Contains(t, txJSON, "CounterpartySignature")
	})

	t.Run("allows inner Batch LoanSet without CounterpartySignature", func(t *testing.T) {
		cl, seen, cleanup := setupWSSubmitCapture(t)
		defer cleanup()

		batchTx := transaction.FlatTransaction{
			"TransactionType":    "Batch",
			"Account":            broker.ClassicAddress.String(),
			"Flags":              uint32(0x00010000),
			"Fee":                "40",
			"Sequence":           uint32(1),
			"LastLedgerSequence": uint32(20),
			"RawTransactions": []map[string]any{
				{"RawTransaction": map[string]any{
					"TransactionType":    "LoanSet",
					"Account":            broker.ClassicAddress.String(),
					"Counterparty":       borrower.ClassicAddress.String(),
					"LoanBrokerID":       "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
					"PrincipalRequested": "5000000",
					"Flags":              uint32(transactiontypes.TfInnerBatchTxn),
					"Fee":                "0",
					"SigningPubKey":      "",
					"Sequence":           uint32(2),
				}},
				{"RawTransaction": map[string]any{
					"TransactionType": "Payment",
					"Account":         broker.ClassicAddress.String(),
					"Destination":     borrower.ClassicAddress.String(),
					"Amount":          "1",
					"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
					"Fee":             "0",
					"SigningPubKey":   "",
					"Sequence":        uint32(3),
				}},
			},
		}
		require.NoError(t, wallet.SignMultiBatch(borrower, &batchTx, nil))

		_, err := cl.SubmitTx(batchTx, &wstypes.SubmitOptions{Wallet: &broker})
		require.NoError(t, err)
		req := <-seen
		require.Equal(t, "submit", req["command"])
		require.NotEmpty(t, req["tx_blob"])
	})

	t.Run("rejects inner Batch LoanSet with forbidden CounterpartySignature fields", func(t *testing.T) {
		cases := []struct {
			name string
			cs   map[string]any
		}{
			{name: "populated single signature", cs: map[string]any{"SigningPubKey": borrower.PublicKey, "TxnSignature": "AABBCC"}},
			{name: "empty TxnSignature field present", cs: map[string]any{"TxnSignature": ""}},
			{name: "empty Signers field present", cs: map[string]any{"Signers": []any{}}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				cl, seen, cleanup := setupWSSubmitCapture(t)
				defer cleanup()
				batchTx := transaction.FlatTransaction{
					"TransactionType":    "Batch",
					"Account":            broker.ClassicAddress.String(),
					"Flags":              uint32(0x00010000),
					"Fee":                "40",
					"Sequence":           uint32(1),
					"LastLedgerSequence": uint32(20),
					"RawTransactions": []map[string]any{
						{"RawTransaction": map[string]any{
							"TransactionType":       "LoanSet",
							"Account":               broker.ClassicAddress.String(),
							"Counterparty":          borrower.ClassicAddress.String(),
							"LoanBrokerID":          "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
							"PrincipalRequested":    "5000000",
							"Flags":                 uint32(transactiontypes.TfInnerBatchTxn),
							"Fee":                   "0",
							"SigningPubKey":         "",
							"Sequence":              uint32(2),
							"CounterpartySignature": tc.cs,
						}},
						{"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         broker.ClassicAddress.String(),
							"Destination":     borrower.ClassicAddress.String(),
							"Amount":          "1",
							"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
							"Fee":             "0",
							"SigningPubKey":   "",
							"Sequence":        uint32(3),
						}},
					},
				}

				_, err := cl.SubmitTx(batchTx, &wstypes.SubmitOptions{Wallet: &broker})
				require.ErrorIs(t, err, ErrInvalidSignedTransaction)
				require.Contains(t, err.Error(), "RawTransactions[0]")

				blob, _, err := broker.Sign(batchTx)
				require.NoError(t, err)
				_, err = cl.SubmitTxBlob(blob, false)
				require.ErrorIs(t, err, ErrInvalidSignedTransaction)
				require.Contains(t, err.Error(), "RawTransactions[0]")

				require.Empty(t, seen)
			})
		}
	})
}

func TestClientAutofillAndSubmitBatchStatelessValidation(t *testing.T) {
	const (
		account     = "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh"
		destination = "rPT1Sjq2YGrBMTttX4GZHjKu9dyfzbpAYe"
	)
	validPayment := func() map[string]any {
		return map[string]any{
			"TransactionType": "Payment",
			"Account":         account,
			"Destination":     destination,
			"Amount":          "1",
			"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
			"Sequence":        uint32(2),
		}
	}

	t.Run("rejects invalid Batch inputs before any WebSocket request", func(t *testing.T) {
		tests := []struct {
			name        string
			tx          transaction.FlatTransaction
			expectedErr error
		}{
			{
				name: "nested Batch with numeric code and explicit outer Fee",
				tx: transaction.FlatTransaction{
					"TransactionType":    71,
					"Account":            account,
					"Fee":                "40",
					"Sequence":           uint32(1),
					"LastLedgerSequence": uint32(100),
					"RawTransactions": []any{
						map[string]any{"RawTransaction": map[string]any{
							"TransactionType": 71,
							"Account":         account,
							"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
							"RawTransactions": []any{},
						}},
						map[string]any{"RawTransaction": validPayment()},
					},
				},
				expectedErr: transactiontypes.ErrBatchNestedTransaction,
			},
			{
				name: "non-zero inner Fee rejected when outer Fee is absent",
				tx: transaction.FlatTransaction{
					"TransactionType": 71,
					"Account":         account,
					"RawTransactions": []any{
						map[string]any{"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         account,
							"Destination":     destination,
							"Amount":          "1",
							"Fee":             "12",
							"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
						}},
						map[string]any{"RawTransaction": validPayment()},
					},
				},
				expectedErr: transactiontypes.ErrBatchInnerTransactionInvalid,
			},
			{
				name: "retired inner type 42 rejected",
				tx: transaction.FlatTransaction{
					"TransactionType": 71,
					"Account":         account,
					"Fee":             "40",
					"RawTransactions": []any{
						map[string]any{"RawTransaction": map[string]any{
							"TransactionType": 42,
							"Account":         account,
							"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
						}},
						map[string]any{"RawTransaction": validPayment()},
					},
				},
				expectedErr: transaction.ErrTransactionTypeMissing,
			},
			{
				name: "single inner rejected",
				tx: transaction.FlatTransaction{
					"TransactionType": "Batch",
					"Account":         account,
					"Fee":             "40",
					"RawTransactions": []any{map[string]any{"RawTransaction": validPayment()}},
				},
				expectedErr: ErrBatchRawTransactionsCount,
			},
			{
				name: "missing TfInnerBatchTxn rejected",
				tx: transaction.FlatTransaction{
					"TransactionType": "Batch",
					"Account":         account,
					"Fee":             "40",
					"RawTransactions": []any{
						map[string]any{"RawTransaction": validPayment()},
						map[string]any{"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         account,
							"Destination":     destination,
							"Amount":          "1",
						}},
					},
				},
				expectedErr: transactiontypes.ErrBatchMissingInnerFlag,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				cl, seen, cleanup := setupWSSubmitCapture(t)
				defer cleanup()
				original := clientinternal.CloneTransaction(tt.tx)

				require.ErrorIs(t, cl.Autofill(&tt.tx), tt.expectedErr)
				require.Empty(t, seen)
				require.Equal(t, original, map[string]any(tt.tx))
			})
		}
	})

	t.Run("normalizes inner numeric Payment DeliverMax and rejects nested Batch on SubmitTx/SubmitTxBlob", func(t *testing.T) {
		cl, seen, cleanup := setupWSSubmitCapture(t)
		defer cleanup()

		deliverMaxBatch := transaction.FlatTransaction{
			"TransactionType":    71,
			"Account":            account,
			"Fee":                "40",
			"Sequence":           uint32(1),
			"LastLedgerSequence": uint32(100),
			"RawTransactions": []any{
				map[string]any{"RawTransaction": map[string]any{
					"TransactionType": 0,
					"Account":         account,
					"Destination":     destination,
					"DeliverMax":      "500",
					"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
					"Sequence":        uint32(2),
				}},
				map[string]any{"RawTransaction": validPayment()},
			},
		}
		require.NoError(t, cl.Autofill(&deliverMaxBatch))
		require.Empty(t, seen)
		inner0 := deliverMaxBatch["RawTransactions"].([]any)[0].(map[string]any)["RawTransaction"].(map[string]any)
		require.Equal(t, "500", inner0["Amount"])
		require.NotContains(t, inner0, "DeliverMax")

		w, err := wallet.FromSeed("sEdSuqBPSQaood2DmNYVkwWTn1oQTj2", "")
		require.NoError(t, err)
		nestedBatch := transaction.FlatTransaction{
			"TransactionType":    71,
			"Account":            w.ClassicAddress.String(),
			"Flags":              uint32(transaction.TfAllOrNothing),
			"Fee":                "40",
			"Sequence":           uint32(1),
			"LastLedgerSequence": uint32(100),
			"RawTransactions": []any{
				map[string]any{"RawTransaction": map[string]any{
					"TransactionType": 71,
					"Account":         w.ClassicAddress.String(),
					"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
					"Fee":             "0",
					"SigningPubKey":   "",
					"Sequence":        uint32(2),
				}},
				map[string]any{"RawTransaction": map[string]any{
					"TransactionType": "Payment",
					"Account":         w.ClassicAddress.String(),
					"Destination":     destination,
					"Amount":          "1",
					"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
					"Fee":             "0",
					"SigningPubKey":   "",
					"Sequence":        uint32(3),
				}},
			},
		}

		_, err = cl.SubmitTx(nestedBatch, &wstypes.SubmitOptions{Autofill: false, Wallet: &w})
		require.ErrorIs(t, err, transactiontypes.ErrBatchNestedTransaction)
		require.Empty(t, seen)

		signedBlob, _, err := w.Sign(nestedBatch)
		require.NoError(t, err)
		_, err = cl.SubmitTxBlob(signedBlob, false)
		require.ErrorIs(t, err, transactiontypes.ErrBatchNestedTransaction)
		require.Empty(t, seen)
	})
}
