package wallet

import (
	"encoding/hex"
	"testing"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	wallettypes "github.com/XRPLF/xrpl-go/xrpl/wallet/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func toMapSlice(raw any) ([]map[string]any, bool) {
	switch v := raw.(type) {
	case []map[string]any:
		return v, true
	case []any:
		out := make([]map[string]any, len(v))
		for i, item := range v {
			m, ok := item.(map[string]any)
			if !ok {
				return nil, false
			}
			out[i] = m
		}
		return out, true
	default:
		return nil, false
	}
}

// Helper function to parse BatchSigners from a flattened or decoded transaction.
func parseBatchSignersFromFlat(flatTx transaction.FlatTransaction) ([]types.BatchSigner, error) {
	batchSignersRaw, ok := toMapSlice(flatTx["BatchSigners"])
	if !ok {
		return nil, nil
	}

	batchSigners := make([]types.BatchSigner, len(batchSignersRaw))
	for i, signerRaw := range batchSignersRaw {
		batchSignerData, ok := signerRaw["BatchSigner"].(map[string]any)
		if !ok {
			continue
		}

		var batchSigner types.BatchSigner
		if account, ok := batchSignerData["Account"].(string); ok {
			batchSigner.BatchSigner.Account = types.Address(account)
		}
		if signingPubKey, ok := batchSignerData["SigningPubKey"].(string); ok {
			batchSigner.BatchSigner.SigningPubKey = signingPubKey
		}
		if txnSignature, ok := batchSignerData["TxnSignature"].(string); ok {
			batchSigner.BatchSigner.TxnSignature = txnSignature
		}
		if signersRaw, ok := toMapSlice(batchSignerData["Signers"]); ok {
			signers := make([]types.Signer, len(signersRaw))
			for j, nestedRaw := range signersRaw {
				if signerData, ok := nestedRaw["Signer"].(map[string]any); ok {
					var signer types.Signer
					if account, ok := signerData["Account"].(string); ok {
						signer.SignerData.Account = types.Address(account)
					}
					if signingPubKey, ok := signerData["SigningPubKey"].(string); ok {
						signer.SignerData.SigningPubKey = signingPubKey
					}
					if txnSignature, ok := signerData["TxnSignature"].(string); ok {
						signer.SignerData.TxnSignature = txnSignature
					}
					signers[j] = signer
				}
			}
			batchSigner.BatchSigner.Signers = signers
		}

		batchSigners[i] = batchSigner
	}

	return batchSigners, nil
}

func validateBatchV11Signature(
	t *testing.T,
	tx transaction.FlatTransaction,
	batchAccount,
	signerAccount,
	publicKey,
	signature string,
) bool {
	t.Helper()

	payload, err := wallettypes.FromFlatBatchTransaction(&tx)
	require.NoError(t, err)
	payload.BatchAccount = batchAccount
	payload.SignerAccount = signerAccount
	encoded, err := binarycodec.EncodeForSigningBatch(payload.Flatten())
	require.NoError(t, err)
	message, err := hex.DecodeString(encoded)
	require.NoError(t, err)
	valid, err := keypairs.Validate(string(message), publicKey, signature)
	require.NoError(t, err)
	return valid
}

func TestSignMultiBatch_BatchV11Payload(t *testing.T) {
	batchAccountWallet, err := FromSeed("sEdTCFHBquP36KursdZ17ZiuZenJZHg", "")
	require.NoError(t, err)
	signerWallet, err := FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)

	newBatch := func() transaction.FlatTransaction {
		return transaction.FlatTransaction{
			"Account":         "rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp",
			"TransactionType": "Batch",
			"Sequence":        uint32(5),
			"Flags":           uint32(transaction.TfAllOrNothing),
			"RawTransactions": []map[string]any{
				{
					"RawTransaction": map[string]any{
						"Account":         batchAccountWallet.ClassicAddress.String(),
						"TransactionType": "Payment",
						"Sequence":        uint32(215),
						"Flags":           uint32(types.TfInnerBatchTxn),
						"Fee":             "0",
						"SigningPubKey":   "",
						"Destination":     "rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK",
						"Amount":          "1",
					},
				},
				{
					"RawTransaction": map[string]any{
						"Account":         "rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK",
						"TransactionType": "Payment",
						"Sequence":        uint32(470),
						"Flags":           uint32(types.TfInnerBatchTxn),
						"Fee":             "0",
						"SigningPubKey":   "",
						"Destination":     "rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp",
						"Amount":          "1",
					},
				},
			},
		}
	}

	t.Run("single-signed Batch signer", func(t *testing.T) {
		tx := newBatch()
		err := SignMultiBatch(batchAccountWallet, &tx, nil)
		require.NoError(t, err)

		batchSigners, err := parseBatchSignersFromFlat(tx)
		require.NoError(t, err)
		require.Len(t, batchSigners, 1)
		signer := batchSigners[0].BatchSigner
		require.True(t, validateBatchV11Signature(
			t,
			tx,
			signer.Account.String(),
			"",
			signer.SigningPubKey,
			signer.TxnSignature,
		))

		tx["Sequence"] = uint32(6)
		require.False(t, validateBatchV11Signature(
			t,
			tx,
			signer.Account.String(),
			"",
			signer.SigningPubKey,
			signer.TxnSignature,
		))
	})

	t.Run("multi-signed Batch signer", func(t *testing.T) {
		tx := newBatch()
		err := SignMultiBatch(signerWallet, &tx, &SignMultiBatchOptions{
			BatchAccount:     wallettypes.NewBatchAccount(batchAccountWallet.ClassicAddress.String()),
			MultisignAccount: signerWallet.ClassicAddress.String(),
		})
		require.NoError(t, err)

		batchSigners, err := parseBatchSignersFromFlat(tx)
		require.NoError(t, err)
		require.Len(t, batchSigners, 1)
		batchSigner := batchSigners[0].BatchSigner
		require.Len(t, batchSigner.Signers, 1)
		signer := batchSigner.Signers[0].SignerData
		require.True(t, validateBatchV11Signature(
			t,
			tx,
			batchSigner.Account.String(),
			signer.Account.String(),
			signer.SigningPubKey,
			signer.TxnSignature,
		))
	})
}

func TestSignMultiBatch_AuthorizingAccounts(t *testing.T) {
	wallet, err := FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)

	tests := []struct {
		name  string
		field string
	}{
		{name: "Delegate", field: "Delegate"},
		{name: "Counterparty", field: "Counterparty"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			firstInner := map[string]any{
				"Account":         "rJy554HmWFFJQGnRfZuoo8nV97XSMq77h7",
				"TransactionType": "Payment",
				"Sequence":        uint32(215),
				"Flags":           uint32(types.TfInnerBatchTxn),
				"Fee":             "0",
				"SigningPubKey":   "",
				"Destination":     "rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK",
				"Amount":          "1",
				tc.field:          wallet.ClassicAddress.String(),
			}
			tx := transaction.FlatTransaction{
				"Account":         "rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp",
				"TransactionType": "Batch",
				"Sequence":        uint32(5),
				"Flags":           uint32(transaction.TfAllOrNothing),
				"RawTransactions": []map[string]any{
					{"RawTransaction": firstInner},
					{
						"RawTransaction": map[string]any{
							"Account":         "rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK",
							"TransactionType": "Payment",
							"Sequence":        uint32(470),
							"Flags":           uint32(types.TfInnerBatchTxn),
							"Fee":             "0",
							"SigningPubKey":   "",
							"Destination":     "rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp",
							"Amount":          "1",
						},
					},
				},
			}

			require.NoError(t, SignMultiBatch(wallet, &tx, nil))
			batchSigners, err := parseBatchSignersFromFlat(tx)
			require.NoError(t, err)
			require.Equal(t, wallet.ClassicAddress.String(), batchSigners[0].BatchSigner.Account.String())
		})
	}
}

func TestSignMultiBatch_ED25519(t *testing.T) {
	// Create test wallets using the same seeds as in TypeScript tests
	// rPZsMhM7jNaixFiiipWUuDPifUXCVNYfb6
	edWallet, err := FromSeed("sEdTCFHBquP36KursdZ17ZiuZenJZHg", "")
	require.NoError(t, err)

	// rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp
	submitWallet, err := FromSeed("sEd7HmQFsoyj5TAm6d98gytM9LJA1MF", "")
	require.NoError(t, err)

	// rwRNeznwHzdfYeKWpevYmax2NSDioyeEtT
	regkeyWallet, err := FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)

	// Create a wallet not included in the batch
	otherWallet, err := New(crypto.ED25519())
	require.NoError(t, err)

	paymentTx1 := &transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account:         types.Address("rPZsMhM7jNaixFiiipWUuDPifUXCVNYfb6"),
			TransactionType: transaction.PaymentTx,
			Flags:           0x40000000,
			Fee:             types.XRPCurrencyAmount(0),
			Sequence:        215,
			SigningPubKey:   "",
		},
		Destination: types.Address("rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK"),
		Amount:      types.XRPCurrencyAmount(5000000),
	}

	paymentTx2 := &transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account:         types.Address("rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK"),
			TransactionType: transaction.PaymentTx,
			Flags:           0x40000000,
			Fee:             types.XRPCurrencyAmount(0),
			Sequence:        470,
			SigningPubKey:   "",
		},
		Destination: types.Address("rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp"),
		Amount:      types.XRPCurrencyAmount(1000000),
	}

	flatPaymentTx1 := paymentTx1.Flatten()
	flatPaymentTx2 := paymentTx2.Flatten()

	// Create test batch transaction
	createBatchTx := func() *transaction.Batch {
		return &transaction.Batch{
			BaseTx: transaction.BaseTx{
				Account:         types.Address("rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp"),
				TransactionType: transaction.BatchTx,
				Sequence:        5,
			},
			RawTransactions: []transaction.RawTransaction{
				{
					RawTransaction: flatPaymentTx1,
				},
				{
					RawTransaction: flatPaymentTx2,
				},
			},
		}
	}

	tc := []struct {
		name          string
		wallet        Wallet
		tx            *transaction.Batch
		opts          SignMultiBatchOptions
		postCheck     func(t *testing.T, tx *transaction.Batch)
		expectedError error
	}{
		{
			name:   "pass - succeeds with ed25519 seed",
			wallet: edWallet,
			tx:     createBatchTx(),
			opts:   SignMultiBatchOptions{},
			postCheck: func(t *testing.T, tx *transaction.Batch) {
				require.NotNil(t, tx.BatchSigners)
				require.Len(t, tx.BatchSigners, 1)

				batchSigner := tx.BatchSigners[0]
				require.Equal(t, types.Address("rPZsMhM7jNaixFiiipWUuDPifUXCVNYfb6"), batchSigner.BatchSigner.Account)
				require.NotEmpty(t, batchSigner.BatchSigner.SigningPubKey)
				require.NotEmpty(t, batchSigner.BatchSigner.TxnSignature)
			},
			expectedError: nil,
		},
		{
			name:   "pass - succeeds with a different account",
			wallet: regkeyWallet,
			tx:     createBatchTx(),
			opts: SignMultiBatchOptions{
				BatchAccount: wallettypes.NewBatchAccount("rPZsMhM7jNaixFiiipWUuDPifUXCVNYfb6"),
			},
			postCheck: func(t *testing.T, tx *transaction.Batch) {
				require.NotNil(t, tx.BatchSigners)
				require.Len(t, tx.BatchSigners, 1)

				batchSigner := tx.BatchSigners[0]
				require.Equal(t, types.Address("rPZsMhM7jNaixFiiipWUuDPifUXCVNYfb6"), batchSigner.BatchSigner.Account)
				require.NotEmpty(t, batchSigner.BatchSigner.SigningPubKey)
				require.NotEmpty(t, batchSigner.BatchSigner.TxnSignature)
			},
			expectedError: nil,
		},
		{
			name:   "pass - succeeds with multisign",
			wallet: regkeyWallet,
			tx:     createBatchTx(),
			opts: SignMultiBatchOptions{
				BatchAccount: wallettypes.NewBatchAccount(edWallet.ClassicAddress.String()),
				Multisign:    true,
			},
			postCheck: func(t *testing.T, tx *transaction.Batch) {
				require.NotNil(t, tx.BatchSigners)
				require.Len(t, tx.BatchSigners, 1)

				batchSigner := tx.BatchSigners[0]
				assert.Equal(t, types.Address("rPZsMhM7jNaixFiiipWUuDPifUXCVNYfb6"), batchSigner.BatchSigner.Account)
				require.NotNil(t, batchSigner.BatchSigner.Signers)
				require.Len(t, batchSigner.BatchSigner.Signers, 1)

				signer := batchSigner.BatchSigner.Signers[0]
				require.Equal(t, types.Address("rwRNeznwHzdfYeKWpevYmax2NSDioyeEtT"), signer.SignerData.Account)
				require.NotEmpty(t, signer.SignerData.SigningPubKey)
				require.NotEmpty(t, signer.SignerData.TxnSignature)
			},
			expectedError: nil,
		},
		{
			name:   "pass - succeeds with multisign + regular key",
			wallet: regkeyWallet,
			tx:     createBatchTx(),
			opts: SignMultiBatchOptions{
				BatchAccount:     wallettypes.NewBatchAccount(edWallet.ClassicAddress.String()),
				MultisignAccount: submitWallet.ClassicAddress.String(),
			},
			postCheck: func(t *testing.T, tx *transaction.Batch) {
				require.NotNil(t, tx.BatchSigners)
				require.Len(t, tx.BatchSigners, 1)

				batchSigner := tx.BatchSigners[0]
				require.Equal(t, types.Address("rPZsMhM7jNaixFiiipWUuDPifUXCVNYfb6"), batchSigner.BatchSigner.Account)
				require.NotNil(t, batchSigner.BatchSigner.Signers)
				require.Len(t, batchSigner.BatchSigner.Signers, 1)

				signer := batchSigner.BatchSigner.Signers[0]
				require.Equal(t, types.Address("rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp"), signer.SignerData.Account)
				require.NotEmpty(t, signer.SignerData.SigningPubKey)
				require.NotEmpty(t, signer.SignerData.TxnSignature)
			},
			expectedError: nil,
		},
		{
			name:          "fail - fails with not-included account",
			wallet:        otherWallet,
			tx:            createBatchTx(),
			opts:          SignMultiBatchOptions{},
			postCheck:     func(t *testing.T, tx *transaction.Batch) {},
			expectedError: ErrBatchAccountNotFound,
		},
	}

	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			tt.tx.SetAllOrNothingFlag()
			txFlat := tt.tx.Flatten()
			err := SignMultiBatch(tt.wallet, &txFlat, &tt.opts)
			if tt.expectedError == nil {
				require.NoError(t, err)
				// Extract BatchSigners from the signed flattened transaction and update the original
				batchSigners, parseErr := parseBatchSignersFromFlat(txFlat)
				require.NoError(t, parseErr)
				tt.tx.BatchSigners = batchSigners
				tt.postCheck(t, tt.tx)
			} else {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError.Error())
			}
		})
	}
}

func TestSignMultiBatch_SECP256K1(t *testing.T) {
	// Create test wallets using the same seeds as in TypeScript tests
	// rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK
	secpWallet, err := FromSeed("spkcsko6Ag3RbCSVXV2FJ8Pd4Zac1", "")
	require.NoError(t, err)

	// Create a wallet not included in the batch
	otherWallet, err := New(crypto.SECP256K1())
	require.NoError(t, err)

	paymentTx1 := &transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account:         types.Address("rJy554HmWFFJQGnRfZuoo8nV97XSMq77h7"),
			TransactionType: transaction.PaymentTx,
			Flags:           0x40000000,
			Fee:             types.XRPCurrencyAmount(0),
			Sequence:        215,
			SigningPubKey:   "",
		},
		Destination: types.Address("rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK"),
		Amount:      types.XRPCurrencyAmount(5000000),
	}

	paymentTx2 := &transaction.Payment{
		BaseTx: transaction.BaseTx{
			Account:         types.Address("rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK"),
			TransactionType: transaction.PaymentTx,
			Flags:           0x40000000,
			Fee:             types.XRPCurrencyAmount(0),
			Sequence:        470,
			SigningPubKey:   "",
		},
		Destination: types.Address("rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp"),
		Amount:      types.XRPCurrencyAmount(1000000),
	}

	flatPaymentTx1 := paymentTx1.Flatten()
	flatPaymentTx2 := paymentTx2.Flatten()
	// Create test batch transaction
	createBatchTx := func() *transaction.Batch {
		return &transaction.Batch{
			BaseTx: transaction.BaseTx{
				Account:         types.Address("rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp"),
				TransactionType: transaction.BatchTx,
				Sequence:        5,
			},
			RawTransactions: []transaction.RawTransaction{
				{
					RawTransaction: flatPaymentTx1,
				},
				{
					RawTransaction: flatPaymentTx2,
				},
			},
		}
	}

	tc := []struct {
		name          string
		wallet        Wallet
		tx            *transaction.Batch
		opts          SignMultiBatchOptions
		postCheck     func(t *testing.T, tx *transaction.Batch)
		expectedError error
	}{
		{
			name:   "pass - succeeds with secp256k1 seed",
			wallet: secpWallet,
			tx:     createBatchTx(),
			opts:   SignMultiBatchOptions{},
			postCheck: func(t *testing.T, tx *transaction.Batch) {
				require.NotNil(t, tx.BatchSigners)
				require.Len(t, tx.BatchSigners, 1)

				batchSigner := tx.BatchSigners[0]
				require.Equal(t, types.Address("rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK"), batchSigner.BatchSigner.Account)
				require.NotEmpty(t, batchSigner.BatchSigner.SigningPubKey)
				require.NotEmpty(t, batchSigner.BatchSigner.TxnSignature)
			},
			expectedError: nil,
		},
		{
			name:          "fail - fails with not-included account",
			wallet:        otherWallet,
			tx:            createBatchTx(),
			opts:          SignMultiBatchOptions{},
			postCheck:     func(t *testing.T, tx *transaction.Batch) {},
			expectedError: ErrBatchAccountNotFound,
		},
	}

	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			tt.tx.SetAllOrNothingFlag()
			txFlat := tt.tx.Flatten()
			err := SignMultiBatch(tt.wallet, &txFlat, &tt.opts)
			if tt.expectedError == nil {
				require.NoError(t, err)
				// Extract BatchSigners from the signed flattened transaction and update the original
				batchSigners, parseErr := parseBatchSignersFromFlat(txFlat)
				require.NoError(t, parseErr)
				tt.tx.BatchSigners = batchSigners
				tt.postCheck(t, tt.tx)
			} else {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError.Error())
			}
		})
	}
}
