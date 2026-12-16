package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/rpc/testutil"
	rpctypes "github.com/XRPLF/xrpl-go/xrpl/rpc/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	transactiontypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	"github.com/XRPLF/xrpl-go/xrpl/wallet"
	"github.com/stretchr/testify/require"
)

const rpcSubmitSuccess = `{
	"result": {
		"engine_result": "tesSUCCESS",
		"engine_result_code": 0,
		"engine_result_message": "The transaction was applied."
	},
	"status": "success",
	"type": "response"
}`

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
		opts         *rpctypes.SubmitOptions
		wantFailHard bool
	}{
		{name: "nil options disable autofill", tx: signedTx(), opts: nil},
		{name: "zero options disable autofill", tx: signedTx(), opts: &rpctypes.SubmitOptions{}},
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
			opts: &rpctypes.SubmitOptions{Autofill: true, Wallet: &signer},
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
			opts: &rpctypes.SubmitOptions{Autofill: true, Wallet: &signer},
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
			cl, requestsSeen := setupRPCSubmitCapture(t)

			response, err := cl.SubmitTx(tt.tx, tt.opts)
			require.NoError(t, err)
			require.Equal(t, "tesSUCCESS", response.EngineResult)
			require.Equal(t, original, map[string]any(tt.tx), "submission must not mutate the caller's map")
			require.Len(t, *requestsSeen, 1)
			require.Equal(t, "submit", (*requestsSeen)[0]["method"])
			params := (*requestsSeen)[0]["params"].([]any)
			require.Equal(t, tt.wantFailHard, params[0].(map[string]any)["fail_hard"] == true)
		})
	}
}

func TestClientSubmitRejectsInvalidSignedForms(t *testing.T) {
	cfg, err := NewClientConfig("http://testnode/", WithNetworkIdentity(0, "1.12.0"))
	require.NoError(t, err)
	cl := NewClient(cfg)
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
	cfg, err := NewClientConfig("http://testnode/", WithNetworkIdentity(0, "1.12.0"))
	require.NoError(t, err)
	cl := NewClient(cfg)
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
	cl, requestsSeen := setupRPCSubmitCapture(t)

	_, err = cl.SubmitTx(tx, &rpctypes.SubmitOptions{Wallet: &signer})
	require.NoError(t, err)
	require.Equal(t, original, map[string]any(tx))

	params := (*requestsSeen)[0]["params"].([]any)
	txBlob := params[0].(map[string]any)["tx_blob"].(string)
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
			cl := setupTestRPCClientForAutofill(t, nil)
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
	cl := setupTestRPCClientForAutofill(t, []string{`{
		"result": {
			"account_data": {"Sequence": 42}
		}
	}`})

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
	cl := setupTestRPCClientForAutofill(t, []string{`{
		"result": {
			"account": "rHb9CJAWyB4rj91VRWn96DkukG4bwdtyTh",
			"account_objects": [{"LedgerEntryType": "Escrow"}],
			"ledger_index": 1,
			"validated": true
		}
	}`})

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
			cl := setupTestRPCClientForAutofill(t, nil)
			require.ErrorIs(t, cl.autofillRawTransactions(context.Background(), &tx), tt.expectedErr)
		})
	}
}

func TestClientAutofillMultisignedFee(t *testing.T) {
	serverInfo := `{"result":{"info":{"validated_ledger":{"base_fee_xrp":0.00001},"load_factor":1}}}`
	tests := []struct {
		name      string
		txType    transaction.TxType
		fee       any
		responses []string
		expected  string
	}{
		{name: "preserves supplied confidential fee", txType: transaction.ConfidentialMPTSendTx, fee: "99", expected: "99"},
		{name: "calculates missing fee once", txType: transaction.PaymentTx, responses: []string{serverInfo}, expected: "30"},
		{name: "confidential multiplier and signers", txType: transaction.ConfidentialMPTSendTx, responses: []string{serverInfo}, expected: "120"},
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
			cl := setupTestRPCClientForAutofill(t, tt.responses)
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
		cl := setupTestRPCClientForAutofill(t, nil)

		require.ErrorIs(t, cl.AutofillMultisigned(&tx, 2), ErrCouldNotGetBaseFeeXrp)
		require.Equal(t, original, map[string]any(tx))
	})
}

func TestClientAutofillMultisignedSponsorAndBatch(t *testing.T) {
	serverInfo := `{"result":{"info":{"validated_ledger":{"base_fee_xrp":0.00001},"load_factor":1}}}`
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
			cl := setupTestRPCClientForAutofill(t, []string{serverInfo})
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
	serverInfo := `{"result":{"info":{"validated_ledger":{"base_fee_xrp":0.00001},"load_factor":1}}}`
	halfDropServerInfo := `{"result":{"info":{"validated_ledger":{"base_fee_xrp":0.000001},"load_factor":10}}}`
	fractionalLoadServerInfo := `{"result":{"info":{"validated_ledger":{"base_fee_xrp":0.00001},"load_factor":1.24}}}`
	highLoadServerInfo := `{"result":{"info":{"validated_ledger":{"base_fee_xrp":1},"load_factor":1000}}}`
	tests := []struct {
		name               string
		txType             string
		fulfillment        string
		fulfillmentPresent bool
		nSigners           uint64
		cushion            float64
		maxFeeXRP          string
		responses          []string
		expected           string
	}{
		{name: "single sign base fee", txType: "Payment", cushion: 1, responses: []string{serverInfo}, expected: "10"},
		{name: "half drop rounds upward", txType: "Payment", cushion: 1.05, responses: []string{halfDropServerInfo}, expected: "11"},
		{name: "maximum fee uses exact decimal", txType: "Payment", cushion: 1, maxFeeXRP: "0.123456", responses: []string{highLoadServerInfo}, expected: "123456"},
		{name: "one multisigner", txType: "Payment", nSigners: 1, cushion: 1, responses: []string{serverInfo}, expected: "20"},
		{name: "two multisigners", txType: "Payment", nSigners: 2, cushion: 1, responses: []string{serverInfo}, expected: "30"},
		{name: "confidential MPT base fee", txType: transaction.ConfidentialMPTSendTx.String(), cushion: 1, responses: []string{serverInfo}, expected: "100"},
		{name: "confidential MPT applies multiplier before rounding", txType: transaction.ConfidentialMPTSendTx.String(), cushion: 1.05, responses: []string{halfDropServerInfo}, expected: "105"},
		{name: "confidential MPT does not amplify a rounded down drop", txType: transaction.ConfidentialMPTSendTx.String(), cushion: 1, responses: []string{fractionalLoadServerInfo}, expected: "124"},
		{name: "confidential MPT with signers on a fractional network fee", txType: transaction.ConfidentialMPTSendTx.String(), nSigners: 2, cushion: 1, responses: []string{fractionalLoadServerInfo}, expected: "149"},
		{name: "fractional network fee rounds once", txType: "Payment", cushion: 1, responses: []string{fractionalLoadServerInfo}, expected: "12"},
		{name: "signers do not amplify a rounded down drop", txType: "Payment", nSigners: 2, cushion: 1, responses: []string{fractionalLoadServerInfo}, expected: "37"},
		{name: "confidential MPT honors maximum fee", txType: transaction.ConfidentialMPTSendTx.String(), cushion: 1, maxFeeXRP: "0.123456", responses: []string{highLoadServerInfo}, expected: "123456"},
		{name: "confidential MPT caps after signer surcharges", txType: transaction.ConfidentialMPTSendTx.String(), nSigners: 2, cushion: 1, maxFeeXRP: "0.00011", responses: []string{serverInfo}, expected: "110"},
		{name: "EscrowFinish absent fulfillment", txType: "EscrowFinish", cushion: 1, responses: []string{serverInfo}, expected: "10"},
		{name: "EscrowFinish empty fulfillment", txType: "EscrowFinish", fulfillmentPresent: true, cushion: 1, responses: []string{serverInfo}, expected: "330"},
		{name: "EscrowFinish below 16-byte fee step", txType: "EscrowFinish", fulfillment: "A0028000", fulfillmentPresent: true, cushion: 1, responses: []string{serverInfo}, expected: "330"},
		{name: "EscrowFinish at 16-byte fee step", txType: "EscrowFinish", fulfillment: "00000000000000000000000000000000", fulfillmentPresent: true, cushion: 1, responses: []string{serverInfo}, expected: "340"},
		{name: "VaultCreate base fee", txType: "VaultCreate", cushion: 1, responses: []string{serverInfo}, expected: "10"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl := setupTestRPCClientForAutofill(t, tt.responses)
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
	const serverInfo = `{"result":{"info":{"validated_ledger":{"base_fee_xrp":0.00001},"load_factor":1}}}`
	tx := transaction.FlatTransaction{
		"TransactionType": transaction.BatchTx,
		"RawTransactions": []map[string]any{
			{"RawTransaction": map[string]any{"TransactionType": transaction.ConfidentialMPTSendTx}},
			{"RawTransaction": map[string]any{"TransactionType": transaction.PaymentTx}},
		},
	}
	cl, requestCount := setupTestRPCClientForAutofillWithRequestCount(t, []string{serverInfo})
	cl.cfg.feeCushion = 1

	require.NoError(t, cl.calculateFeePerTransactionType(context.Background(), &tx, 0))
	// One server_info answers the Batch and both inner transactions.
	require.Equal(t, 1, requestCount())
	require.Equal(t, "130", tx["Fee"])
	rawTransactions := tx["RawTransactions"].([]map[string]any)
	require.NotContains(t, rawTransactions[0]["RawTransaction"].(map[string]any), "Fee")
	require.NotContains(t, rawTransactions[1]["RawTransaction"].(map[string]any), "Fee")
}

func TestClientAutofillSignedBatchAndLoanSetFees(t *testing.T) {
	const (
		serverInfo      = `{"result":{"info":{"validated_ledger":{"base_fee_xrp":0.00001},"load_factor":1}}}`
		loanBrokerID    = "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"
		accountInfoResp = `{"result":{"account_data":{"Sequence":1},"signer_lists":[]}}`
	)

	submitter, err := wallet.FromSeed("sEdSuqBPSQaood2DmNYVkwWTn1oQTj2", "")
	require.NoError(t, err)
	counterparty, err := wallet.FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)

	newSignedBatch := func(t *testing.T) transaction.FlatTransaction {
		t.Helper()
		tx := transaction.FlatTransaction{
			"TransactionType":    "Batch",
			"Account":            submitter.ClassicAddress.String(),
			"Flags":              uint32(transaction.TfAllOrNothing),
			"Sequence":           uint32(1),
			"LastLedgerSequence": uint32(20),
			"RawTransactions": []map[string]any{
				{
					"RawTransaction": map[string]any{
						"TransactionType":    "LoanSet",
						"Account":            submitter.ClassicAddress.String(),
						"Counterparty":       counterparty.ClassicAddress.String(),
						"LoanBrokerID":       loanBrokerID,
						"PrincipalRequested": "100000",
						"Flags":              uint32(transactiontypes.TfInnerBatchTxn),
						"Sequence":           uint32(2),
						"Fee":                "0",
						"SigningPubKey":      "",
					},
				},
				{
					"RawTransaction": map[string]any{
						"TransactionType": "Payment",
						"Account":         submitter.ClassicAddress.String(),
						"Destination":     counterparty.ClassicAddress.String(),
						"Amount":          "1",
						"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
						"Sequence":        uint32(3),
						"Fee":             "0",
						"SigningPubKey":   "",
					},
				},
			},
		}
		require.NoError(t, wallet.SignMultiBatch(counterparty, &tx, nil))
		return tx
	}

	t.Run("SignMultiBatch then Autofill counts present BatchSigners", func(t *testing.T) {
		tx := newSignedBatch(t)
		cl, requestCount := setupTestRPCClientForAutofillWithRequestCount(t, []string{serverInfo})

		require.NoError(t, cl.Autofill(&tx))
		require.Equal(t, 1, requestCount())
		// Default cushion 1.2 * (2 Batch + 1 BatchSigner + 2 inner txs) * 10 drops = 60 drops.
		require.Equal(t, "60", tx["Fee"])
	})

	t.Run("SignMultiBatch then getSignedTx with autofill counts present BatchSigners", func(t *testing.T) {
		tx := newSignedBatch(t)
		cl, requestCount := setupTestRPCClientForAutofillWithRequestCount(t, []string{serverInfo})

		txBlob, err := cl.getSignedTx(context.Background(), tx, true, &submitter)
		require.NoError(t, err)
		require.Equal(t, 1, requestCount())

		decoded, err := binarycodec.Decode(txBlob)
		require.NoError(t, err)
		require.Equal(t, "60", decoded["Fee"])
	})

	t.Run("SignMultiBatch then AutofillMultisigned does not double count BatchSigners", func(t *testing.T) {
		tx := newSignedBatch(t)
		cl, requestCount := setupTestRPCClientForAutofillWithRequestCount(t, []string{serverInfo})

		require.NoError(t, cl.AutofillMultisigned(&tx, 1))
		require.Equal(t, 1, requestCount())
		require.Equal(t, "60", tx["Fee"])
	})

	t.Run("standalone LoanSet fee calculation is unchanged", func(t *testing.T) {
		tx := transaction.FlatTransaction{
			"TransactionType":    "LoanSet",
			"Account":            submitter.ClassicAddress.String(),
			"Counterparty":       counterparty.ClassicAddress.String(),
			"LoanBrokerID":       loanBrokerID,
			"PrincipalRequested": "100000",
			"Sequence":           uint32(1),
			"LastLedgerSequence": uint32(20),
		}
		cl, requestCount := setupTestRPCClientForAutofillWithRequestCount(t, []string{serverInfo, accountInfoResp})

		require.NoError(t, cl.Autofill(&tx))
		require.Equal(t, 2, requestCount())
		// Default cushion 1.2 * (1 base + 1 counterparty signer) * 10 drops = 24 drops.
		require.Equal(t, "24", tx["Fee"])
	})
}

func TestClientSubmitTxBlobWorkerUsesDecodedTransaction(t *testing.T) {
	cl, requestsSeen := setupRPCSubmitCapture(t)
	tx := map[string]any{
		"TransactionType": "Payment",
		"SigningPubKey":   "AABB",
		"TxnSignature":    "CCDD",
	}

	response, err := cl.submitTxBlob(context.Background(), "not-hex", tx, false)
	require.NoError(t, err)
	require.Equal(t, "tesSUCCESS", response.EngineResult)
	require.Len(t, *requestsSeen, 1)
}

func TestClientInvalidMaximumFeeUsesPublicError(t *testing.T) {
	cl := setupTestRPCClientForAutofill(t, []string{`{"result":{"info":{"validated_ledger":{"base_fee_xrp":0.00001},"load_factor":1}}}`})
	cl.cfg.maxFeeXRP = "invalid"
	tx := transaction.FlatTransaction{"TransactionType": "Payment"}
	require.ErrorIs(
		t,
		cl.calculateFeePerTransactionType(context.Background(), &tx, 0),
		ErrInvalidFeeValue,
	)
}

func TestClientSubmitTxBlobStructuralPreflight(t *testing.T) {
	partialBlob, err := binarycodec.Encode(map[string]any{
		"TransactionType": "Payment",
		"Account":         "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
		"SigningPubKey":   "AABB",
	})
	require.NoError(t, err)
	cfg, err := NewClientConfig("http://testnode/", WithNetworkIdentity(0, "1.12.0"))
	require.NoError(t, err)
	cl := NewClient(cfg)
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
	cl, _ = setupRPCSubmitCapture(t)
	_, err = cl.SubmitTxBlob(multisignedBlob, false)
	require.NoError(t, err)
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
	cl, _ := setupRPCSubmitCapture(t)

	response, err := cl.SubmitMultisigned(blob, false)
	require.NoError(t, err)
	require.Equal(t, "tesSUCCESS", response.EngineResult)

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

func setupRPCSubmitCapture(t *testing.T) (*Client, *[]map[string]any) {
	t.Helper()
	seen := make([]map[string]any, 0, 1)
	mock := &testutil.JSONRPCMockClient{}
	mock.DoFunc = func(req *http.Request) (*http.Response, error) {
		payload, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		var decoded map[string]any
		require.NoError(t, json.Unmarshal(payload, &decoded))
		seen = append(seen, decoded)
		return testutil.MockResponse(rpcSubmitSuccess, http.StatusOK, mock)(req)
	}
	cfg, err := NewClientConfig(
		"http://testnode/",
		WithHTTPClient(mock),
		WithNetworkIdentity(0, "1.12.0"),
	)
	require.NoError(t, err)
	return NewClient(cfg), &seen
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
			cl := setupTestRPCClientForAutofill(t, []string{`{"result":{"account_data":{"Sequence":42}}}`})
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
		cl, seen := setupRPCSubmitCapture(t)

		_, err := cl.SubmitTxBlob(brokerBlob, false)
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		_, err = cl.SubmitTx(baseLoanSet(), &rpctypes.SubmitOptions{Wallet: &broker})
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		_, err = cl.SubmitTxAndWait(baseLoanSet(), &rpctypes.SubmitOptions{Wallet: &broker})
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		_, err = cl.SubmitTxBlobAndWait(brokerBlob, false)
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		_, err = cl.SubmitMultisigned(brokerMultisigBlob, false)
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		require.Empty(t, *seen)
	})

	t.Run("rejects map LoanSet before network access, autofill, signing, or encoding", func(t *testing.T) {
		var calls int
		mock := &testutil.JSONRPCMockClient{}
		mock.DoFunc = func(*http.Request) (*http.Response, error) {
			calls++
			return nil, errors.New("unexpected network call")
		}
		cfg, err := NewClientConfig("http://testnode/", WithHTTPClient(mock))
		require.NoError(t, err)
		coldClient := NewClient(cfg)

		unsignedNoSeq := baseLoanSet()
		delete(unsignedNoSeq, "Sequence")

		for _, autofill := range []bool{false, true} {
			_, err := coldClient.SubmitTx(unsignedNoSeq, &rpctypes.SubmitOptions{Wallet: &broker, Autofill: autofill})
			require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

			_, err = coldClient.SubmitTxAndWait(unsignedNoSeq, &rpctypes.SubmitOptions{Wallet: &broker, Autofill: autofill})
			require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)
		}

		nilCS := baseLoanSet()
		nilCS["CounterpartySignature"] = nil
		_, err = coldClient.SubmitTx(nilCS, &rpctypes.SubmitOptions{Wallet: &broker})
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)

		badCS := baseLoanSet()
		badCS["CounterpartySignature"] = "bad"
		_, err = coldClient.SubmitTx(badCS, &rpctypes.SubmitOptions{Wallet: &broker})
		require.ErrorIs(t, err, ErrLoanSetMissingCounterpartySignature)
		require.ErrorIs(t, err, ErrInvalidSignedTransaction)

		require.Zero(t, calls)
	})

	t.Run("accepts standalone LoanSet with CounterpartySignature", func(t *testing.T) {
		cl, seen := setupRPCSubmitCapture(t)

		_, signedBlob, _, err := wallet.SignLoanSetByCounterpartyBlob(borrower, brokerBlob, nil)
		require.NoError(t, err)
		_, err = cl.SubmitTxBlob(signedBlob, false)
		require.NoError(t, err)

		_, multisignedBlob, _, err := wallet.SignLoanSetByCounterpartyBlob(borrowerSigner, brokerMultisigBlob, &wallet.SignLoanSetByCounterpartyOptions{Multisign: true})
		require.NoError(t, err)
		_, err = cl.SubmitMultisigned(multisignedBlob, false)
		require.NoError(t, err)

		require.Len(t, *seen, 2)
		require.Equal(t, "submit", (*seen)[0]["method"])
		params0 := (*seen)[0]["params"].([]any)[0].(map[string]any)
		require.Equal(t, signedBlob, params0["tx_blob"])

		require.Equal(t, "submit_multisigned", (*seen)[1]["method"])
		params1 := (*seen)[1]["params"].([]any)[0].(map[string]any)
		txJSON := params1["tx_json"].(map[string]any)
		require.Equal(t, "LoanSet", txJSON["TransactionType"])
		require.Contains(t, txJSON, "CounterpartySignature")
	})

	t.Run("allows inner Batch LoanSet without CounterpartySignature", func(t *testing.T) {
		cl, seen := setupRPCSubmitCapture(t)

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

		_, err := cl.SubmitTx(batchTx, &rpctypes.SubmitOptions{Wallet: &broker})
		require.NoError(t, err)
		require.Len(t, *seen, 1)
		require.Equal(t, "submit", (*seen)[0]["method"])
		params := (*seen)[0]["params"].([]any)[0].(map[string]any)
		require.NotEmpty(t, params["tx_blob"])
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
				cl, seen := setupRPCSubmitCapture(t)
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

				_, err := cl.SubmitTx(batchTx, &rpctypes.SubmitOptions{Wallet: &broker})
				require.ErrorIs(t, err, ErrInvalidSignedTransaction)
				require.Contains(t, err.Error(), "RawTransactions[0]")

				blob, _, err := broker.Sign(batchTx)
				require.NoError(t, err)
				_, err = cl.SubmitTxBlob(blob, false)
				require.ErrorIs(t, err, ErrInvalidSignedTransaction)
				require.Contains(t, err.Error(), "RawTransactions[0]")

				require.Empty(t, *seen)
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

	t.Run("rejects invalid Batch inputs before any RPC request", func(t *testing.T) {
		tests := []struct {
			name        string
			tx          transaction.FlatTransaction
			expectedErr error
			errContains string
		}{
			{
				name: "nested Batch with numeric code, []any, and explicit outer Fee",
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
				errContains: "RawTransactions[0]",
			},
			{
				name: "nested Batch with string name, []map[string]any, and omitted outer Fee",
				tx: transaction.FlatTransaction{
					"TransactionType": "Batch",
					"Account":         account,
					"RawTransactions": []map[string]any{
						{"RawTransaction": validPayment()},
						{"RawTransaction": map[string]any{
							"TransactionType": "Batch",
							"Account":         account,
							"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
						}},
					},
				},
				expectedErr: transactiontypes.ErrBatchNestedTransaction,
				errContains: "RawTransactions[1]",
			},
			{
				name: "non-zero inner Fee rejected even when outer Fee is absent",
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
				errContains: "RawTransactions[0]",
			},
			{
				name: "nil inner Fee rejected even when outer Fee is absent",
				tx: transaction.FlatTransaction{
					"TransactionType": 71,
					"Account":         account,
					"RawTransactions": []any{
						map[string]any{"RawTransaction": map[string]any{
							"TransactionType": "Payment",
							"Account":         account,
							"Destination":     destination,
							"Amount":          "1",
							"Fee":             nil,
							"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
						}},
						map[string]any{"RawTransaction": validPayment()},
					},
				},
				expectedErr: transactiontypes.ErrBatchInnerTransactionInvalid,
				errContains: "RawTransactions[0]",
			},
			{
				name: "retired numeric inner type 42",
				tx: transaction.FlatTransaction{
					"TransactionType": 71,
					"Account":         account,
					"Fee":             "40",
					"RawTransactions": []any{
						map[string]any{"RawTransaction": validPayment()},
						map[string]any{"RawTransaction": map[string]any{
							"TransactionType": 42,
							"Account":         account,
							"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
						}},
					},
				},
				expectedErr: transaction.ErrTransactionTypeMissing,
				errContains: "RawTransactions[1]",
			},
			{
				name: "retired named inner type XChainCommit",
				tx: transaction.FlatTransaction{
					"TransactionType": "Batch",
					"Account":         account,
					"RawTransactions": []any{
						map[string]any{"RawTransaction": map[string]any{
							"TransactionType": "XChainCommit",
							"Account":         account,
							"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
						}},
						map[string]any{"RawTransaction": validPayment()},
					},
				},
				expectedErr: transaction.ErrTransactionTypeMissing,
				errContains: "RawTransactions[0]",
			},
			{
				name: "single inner transaction rejected",
				tx: transaction.FlatTransaction{
					"TransactionType": "Batch",
					"Account":         account,
					"Fee":             "40",
					"RawTransactions": []any{
						map[string]any{"RawTransaction": validPayment()},
					},
				},
				expectedErr: ErrBatchRawTransactionsCount,
			},
			{
				name: "missing TfInnerBatchTxn flag rejected",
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
				errContains: "RawTransactions[1]",
			},
			{
				name: "conflicting inner Payment DeliverMax and Amount rejected",
				tx: transaction.FlatTransaction{
					"TransactionType": 71,
					"Account":         account,
					"RawTransactions": []any{
						map[string]any{"RawTransaction": map[string]any{
							"TransactionType": 0,
							"Account":         account,
							"Destination":     destination,
							"Amount":          "1",
							"DeliverMax":      "2",
							"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
						}},
						map[string]any{"RawTransaction": validPayment()},
					},
				},
				expectedErr: ErrAmountAndDeliverMaxMustBeIdentical,
				errContains: "RawTransactions[0]",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				cl, seen := setupRPCSubmitCapture(t)
				original := clientinternal.CloneTransaction(tt.tx)

				err := cl.Autofill(&tt.tx)
				require.ErrorIs(t, err, tt.expectedErr)
				if tt.errContains != "" {
					require.ErrorContains(t, err, tt.errContains)
				}
				require.Empty(t, *seen, "stateless Batch validation must not issue RPC requests")
				require.Equal(t, original, map[string]any(tt.tx), "failed autofill must not mutate caller map")
			})
		}
	})

	t.Run("normalizes inner numeric Payment DeliverMax in Autofill", func(t *testing.T) {
		tx := transaction.FlatTransaction{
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
		cl, seen := setupRPCSubmitCapture(t)
		require.NoError(t, cl.Autofill(&tx))
		require.Empty(t, *seen)

		inners := tx["RawTransactions"].([]any)
		inner0 := inners[0].(map[string]any)["RawTransaction"].(map[string]any)
		require.Equal(t, "500", inner0["Amount"])
		require.NotContains(t, inner0, "DeliverMax")
		require.Equal(t, "0", inner0["Fee"])
		signingPubKey, ok := inner0["SigningPubKey"].(string)
		require.True(t, ok)
		require.Empty(t, signingPubKey)
	})

	t.Run("accepts named-string types.Address inner Account before normalization", func(t *testing.T) {
		tx := transaction.FlatTransaction{
			"TransactionType":    transaction.BatchTx,
			"Account":            transactiontypes.Address(account),
			"Fee":                "40",
			"Sequence":           uint32(1),
			"LastLedgerSequence": uint32(100),
			"RawTransactions": []map[string]any{
				{"RawTransaction": map[string]any{
					"TransactionType": transaction.PaymentTx,
					"Account":         transactiontypes.Address(account),
					"Destination":     destination,
					"Amount":          "1",
					"Flags":           uint32(transactiontypes.TfInnerBatchTxn),
					"Sequence":        uint32(2),
				}},
				{"RawTransaction": validPayment()},
			},
		}
		cl, seen := setupRPCSubmitCapture(t)
		require.NoError(t, cl.Autofill(&tx))
		require.Empty(t, *seen)
		inner0 := tx["RawTransactions"].([]map[string]any)[0]["RawTransaction"].(map[string]any)
		require.Equal(t, account, inner0["Account"])
	})

	t.Run("rejects nested Batch on SubmitTx without autofill and on SubmitTxBlob", func(t *testing.T) {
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

		cl, seen := setupRPCSubmitCapture(t)
		_, err = cl.SubmitTx(nestedBatch, &rpctypes.SubmitOptions{Autofill: false, Wallet: &w})
		require.ErrorIs(t, err, transactiontypes.ErrBatchNestedTransaction)
		require.Empty(t, *seen)

		signedBlob, _, err := w.Sign(nestedBatch)
		require.NoError(t, err)
		_, err = cl.SubmitTxBlob(signedBlob, false)
		require.ErrorIs(t, err, transactiontypes.ErrBatchNestedTransaction)
		require.Empty(t, *seen)
	})
}
