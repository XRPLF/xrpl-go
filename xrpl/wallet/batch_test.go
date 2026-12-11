package wallet

import (
	"bytes"
	"encoding/hex"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/crypto"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	wallettypes "github.com/XRPLF/xrpl-go/xrpl/wallet/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Helper function to parse BatchSigners from flattened transaction
func parseBatchSignersFromFlat(flatTx transaction.FlatTransaction) ([]types.BatchSigner, error) {
	batchSignersRaw, ok := flatTx["BatchSigners"].([]map[string]any)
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
		// Parse Account
		if account, ok := batchSignerData["Account"].(string); ok {
			batchSigner.BatchSigner.Account = types.Address(account)
		}

		// Parse SigningPubKey
		if signingPubKey, ok := batchSignerData["SigningPubKey"].(string); ok {
			batchSigner.BatchSigner.SigningPubKey = signingPubKey
		}

		// Parse TxnSignature
		if txnSignature, ok := batchSignerData["TxnSignature"].(string); ok {
			batchSigner.BatchSigner.TxnSignature = txnSignature
		}

		// Parse Signers (for multisign)
		if signersRaw, ok := batchSignerData["Signers"].([]map[string]any); ok {
			signers := make([]types.Signer, len(signersRaw))
			for j, signerRaw := range signersRaw {
				if signerData, ok := signerRaw["Signer"].(map[string]any); ok {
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

func TestSignMultiBatch_SponsorAndAddressEquivalence(t *testing.T) {
	outerWallet, err := FromSeed("sEd7HmQFsoyj5TAm6d98gytM9LJA1MF", "")
	require.NoError(t, err)
	sponsorWallet, err := FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)
	innerAccountWallet, err := FromSeed("sEdTCFHBquP36KursdZ17ZiuZenJZHg", "")
	require.NoError(t, err)

	outerXAddr, err := addresscodec.ClassicAddressToXAddress(outerWallet.ClassicAddress.String(), 0, false, false)
	require.NoError(t, err)
	sponsorXAddr, err := addresscodec.ClassicAddressToXAddress(sponsorWallet.ClassicAddress.String(), 0, false, false)
	require.NoError(t, err)
	sponsorTaggedXAddr, err := addresscodec.ClassicAddressToXAddress(sponsorWallet.ClassicAddress.String(), 42, true, false)
	require.NoError(t, err)
	innerAccountXAddr, err := addresscodec.ClassicAddressToXAddress(innerAccountWallet.ClassicAddress.String(), 0, false, false)
	require.NoError(t, err)

	baseBatch := func(firstInner map[string]any) transaction.FlatTransaction {
		return transaction.FlatTransaction{
			"Account":         outerWallet.ClassicAddress.String(),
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
						"Destination":     outerWallet.ClassicAddress.String(),
						"Amount":          "1",
					},
				},
			},
		}
	}

	baseInner := func() map[string]any {
		return map[string]any{
			"Account":         innerAccountWallet.ClassicAddress.String(),
			"TransactionType": "CheckCreate",
			"Sequence":        uint32(215),
			"Flags":           uint32(types.TfInnerBatchTxn),
			"Fee":             "0",
			"SigningPubKey":   "",
			"Destination":     "rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK",
			"SendMax":         "1000000",
		}
	}

	tests := []struct {
		name        string
		wallet      Wallet
		opts        *SignMultiBatchOptions
		setupInner  func(map[string]any)
		wantErr     error
		wantAccount string
	}{
		{
			name:   "co-signed sponsor with empty SigningPubKey placeholder",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantAccount: sponsorWallet.ClassicAddress.String(),
		},
		{
			name:   "co-signed sponsor with empty SponsorSignature object",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{}
			},
			wantAccount: sponsorWallet.ClassicAddress.String(),
		},
		{
			name:   "co-signed sponsor encoded as X-address matches classic wallet",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorXAddr
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantAccount: sponsorWallet.ClassicAddress.String(),
		},
		{
			name:   "co-signed sponsor multisigned via BatchAccount option",
			wallet: innerAccountWallet,
			opts: &SignMultiBatchOptions{
				BatchAccount: wallettypes.NewBatchAccount(sponsorWallet.ClassicAddress.String()),
				Multisign:    true,
			},
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantAccount: sponsorWallet.ClassicAddress.String(),
		},
		{
			name:   "co-signed sponsor multisigned via X-address BatchAccount option normalizes to classic",
			wallet: innerAccountWallet,
			opts: &SignMultiBatchOptions{
				BatchAccount:     wallettypes.NewBatchAccount(sponsorXAddr),
				MultisignAccount: innerAccountXAddr,
			},
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantAccount: sponsorWallet.ClassicAddress.String(),
		},
		{
			name:   "tagged X-address BatchAccount is rejected",
			wallet: innerAccountWallet,
			opts: &SignMultiBatchOptions{
				BatchAccount: wallettypes.NewBatchAccount(sponsorTaggedXAddr),
			},
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantErr: ErrAddressHasTag,
		},
		{
			name:   "tagged X-address MultisignAccount is rejected",
			wallet: innerAccountWallet,
			opts: &SignMultiBatchOptions{
				BatchAccount:     wallettypes.NewBatchAccount(sponsorWallet.ClassicAddress.String()),
				MultisignAccount: sponsorTaggedXAddr,
			},
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantErr: ErrAddressHasTag,
		},
		{
			name:   "zero-account BatchAccount is rejected",
			wallet: innerAccountWallet,
			opts: &SignMultiBatchOptions{
				BatchAccount: wallettypes.NewBatchAccount("rrrrrrrrrrrrrrrrrrrrrhoLvTp"),
			},
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantErr: transaction.ErrSignerAccountZero,
		},
		{
			name:   "zero-account MultisignAccount is rejected",
			wallet: innerAccountWallet,
			opts: &SignMultiBatchOptions{
				BatchAccount:     wallettypes.NewBatchAccount(sponsorWallet.ClassicAddress.String()),
				MultisignAccount: "rrrrrrrrrrrrrrrrrrrrrhoLvTp",
			},
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantErr: transaction.ErrSignerAccountZero,
		},
		{
			name:   "pre-funded sponsor without SponsorSignature is rejected",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
			},
			wantErr: ErrBatchAccountNotFound,
		},
		{
			name:   "untyped nil SponsorSignature is rejected",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = nil
			},
			wantErr: transaction.ErrInvalidSponsorSignature,
		},
		{
			name:   "typed nil SponsorSignature map is rejected",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any(nil)
			},
			wantErr: transaction.ErrInnerBatchSponsorSignature,
		},
		{
			name:   "signed inner SponsorSignature is rejected",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"TxnSignature": "ABCD"}
			},
			wantErr: transaction.ErrInnerBatchSponsorSignature,
		},
		{
			name:   "fee sponsorship on inner Batch transaction is rejected",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorFee
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantErr: transaction.ErrInnerBatchFeeSponsorship,
		},
		{
			name:   "inner transaction missing TfInnerBatchTxn with signed sponsor fields is rejected",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				delete(inner, "Flags")
				inner["SigningPubKey"] = innerAccountWallet.PublicKey
				inner["TxnSignature"] = "ABCD"
				inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorFee
				inner["SponsorSignature"] = map[string]any{
					"SigningPubKey": sponsorWallet.PublicKey,
					"TxnSignature":  "ABCD",
				}
			},
			wantErr: types.ErrBatchMissingInnerFlag,
		},
		{
			name:   "inner transaction without TfInnerBatchTxn flag bit is rejected",
			wallet: innerAccountWallet,
			setupInner: func(inner map[string]any) {
				inner["Flags"] = uint32(0)
			},
			wantErr: types.ErrBatchMissingInnerFlag,
		},
		{
			name:   "outer account sponsoring inner transaction is rejected",
			wallet: outerWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = outerWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantErr: ErrBatchAccountNotFound,
		},
		{
			name:   "outer account as X-address sponsoring inner transaction is rejected",
			wallet: outerWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = outerXAddr
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantErr: ErrBatchAccountNotFound,
		},
		{
			name:   "inner Account as X-address matches classic wallet",
			wallet: innerAccountWallet,
			setupInner: func(inner map[string]any) {
				inner["Account"] = innerAccountXAddr
			},
			wantAccount: innerAccountWallet.ClassicAddress.String(),
		},
		{
			name:   "inner Delegate as X-address matches classic wallet",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				inner["Delegate"] = sponsorXAddr
			},
			wantAccount: sponsorWallet.ClassicAddress.String(),
		},
		{
			name:   "inner Counterparty as X-address matches classic wallet",
			wallet: sponsorWallet,
			setupInner: func(inner map[string]any) {
				inner["Counterparty"] = sponsorXAddr
			},
			wantAccount: sponsorWallet.ClassicAddress.String(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inner := baseInner()
			tc.setupInner(inner)
			tx := baseBatch(inner)

			err := SignMultiBatch(tc.wallet, &tx, tc.opts)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			batchSigners, err := parseBatchSignersFromFlat(tx)
			require.NoError(t, err)
			require.Len(t, batchSigners, 1)
			require.Equal(t, tc.wantAccount, batchSigners[0].BatchSigner.Account.String())
			if len(batchSigners[0].BatchSigner.Signers) > 0 {
				require.True(t, addresscodec.IsValidClassicAddress(batchSigners[0].BatchSigner.Signers[0].SignerData.Account.String()))
			}
		})
	}

	t.Run("nil transaction returns ErrNilTransaction", func(t *testing.T) {
		require.ErrorIs(t, SignMultiBatch(sponsorWallet, nil, nil), ErrNilTransaction)
		var nilTx transaction.FlatTransaction
		require.ErrorIs(t, SignMultiBatch(sponsorWallet, &nilTx, nil), ErrNilTransaction)
	})

	t.Run("missing or invalid outer Account fails before sponsor matching", func(t *testing.T) {
		inner := baseInner()
		inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
		inner["SponsorFlags"] = types.SpfSponsorReserve
		inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
		tx := baseBatch(inner)
		delete(tx, "Account")

		err := SignMultiBatch(sponsorWallet, &tx, nil)
		require.ErrorIs(t, err, wallettypes.ErrAccountFieldIsNotAString)

		tx["Account"] = "not-an-address"
		err = SignMultiBatch(sponsorWallet, &tx, nil)
		require.ErrorContains(t, err, "outer account:")
	})

	t.Run("errors wrap failing field and raw transaction index", func(t *testing.T) {
		tx := baseBatch(baseInner())
		err := SignMultiBatch(innerAccountWallet, &tx, &SignMultiBatchOptions{
			BatchAccount: wallettypes.NewBatchAccount(sponsorTaggedXAddr),
		})
		require.ErrorIs(t, err, ErrAddressHasTag)
		require.ErrorContains(t, err, "batch account:")

		err = SignMultiBatch(innerAccountWallet, &tx, &SignMultiBatchOptions{
			BatchAccount:     wallettypes.NewBatchAccount(innerAccountWallet.ClassicAddress.String()),
			MultisignAccount: sponsorTaggedXAddr,
		})
		require.ErrorIs(t, err, ErrAddressHasTag)
		require.ErrorContains(t, err, "multisign account:")

		innerMissingFlag := baseInner()
		delete(innerMissingFlag, "Flags")
		txMissingFlag := baseBatch(innerMissingFlag)
		err = SignMultiBatch(innerAccountWallet, &txMissingFlag, nil)
		require.ErrorIs(t, err, types.ErrBatchMissingInnerFlag)
		require.ErrorContains(t, err, "raw transaction 0:")
	})

	t.Run("untagged X-address BatchAccount combines cleanly via CombineBatchSigners", func(t *testing.T) {
		newBatch := func() *transaction.Batch {
			inner := baseInner()
			inner["Sponsor"] = sponsorWallet.ClassicAddress.String()
			inner["SponsorFlags"] = types.SpfSponsorReserve
			inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			return &transaction.Batch{
				BaseTx: transaction.BaseTx{
					Account:         outerWallet.ClassicAddress,
					TransactionType: transaction.BatchTx,
					Flags:           transaction.TfAllOrNothing,
					Sequence:        5,
				},
				RawTransactions: []types.RawTransaction{
					{RawTransaction: inner},
					{
						RawTransaction: map[string]any{
							"Account":         "rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK",
							"TransactionType": "Payment",
							"Sequence":        uint32(470),
							"Flags":           uint32(types.TfInnerBatchTxn),
							"Fee":             "0",
							"SigningPubKey":   "",
							"Destination":     outerWallet.ClassicAddress.String(),
							"Amount":          "1",
						},
					},
				},
			}
		}

		sponsorTx := newBatch()
		sponsorFlat := sponsorTx.Flatten()
		require.NoError(t, SignMultiBatch(sponsorWallet, &sponsorFlat, &SignMultiBatchOptions{
			BatchAccount: wallettypes.NewBatchAccount(sponsorXAddr),
		}))
		sponsorSigners, err := parseBatchSignersFromFlat(sponsorFlat)
		require.NoError(t, err)
		sponsorTx.BatchSigners = sponsorSigners

		accountTx := newBatch()
		accountFlat := accountTx.Flatten()
		require.NoError(t, SignMultiBatch(innerAccountWallet, &accountFlat, nil))
		accountSigners, err := parseBatchSignersFromFlat(accountFlat)
		require.NoError(t, err)
		accountTx.BatchSigners = accountSigners

		combinedBlob, err := CombineBatchSigners([]transaction.Batch{*sponsorTx, *accountTx})
		require.NoError(t, err)
		require.NotEmpty(t, combinedBlob)

		decoded, err := binarycodec.Decode(combinedBlob)
		require.NoError(t, err)
		batchSigners, ok := decoded["BatchSigners"].([]any)
		require.True(t, ok)
		require.Len(t, batchSigners, 2)
	})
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
			RawTransactions: []types.RawTransaction{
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
			RawTransactions: []types.RawTransaction{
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

func TestCombineBatchSigners(t *testing.T) {
	// Create test wallets using the same seeds as in TypeScript tests
	// rPZsMhM7jNaixFiiipWUuDPifUXCVNYfb6
	edWallet, err := FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)

	// rPMh7Pi9ct699iZUTWaytJUoHcJ7cgyziK
	secpWallet, err := FromSeed("spkcsko6Ag3RbCSVXV2FJ8Pd4Zac1", "")
	require.NoError(t, err)

	// rJCxK2hX9tDMzbnn3cg1GU2g19Kfmhzxkp
	submitWallet, err := FromSeed("sEd7HmQFsoyj5TAm6d98gytM9LJA1MF", "")
	require.NoError(t, err)

	// Helper function to create original batch transaction
	createOriginalBatchTx := func() *transaction.Batch {
		paymentTx1 := &transaction.Payment{
			BaseTx: transaction.BaseTx{
				Account:         types.Address(edWallet.ClassicAddress.String()),
				TransactionType: transaction.PaymentTx,
				Flags:           0x40000000,
				Fee:             types.XRPCurrencyAmount(0),
				Sequence:        215,
				SigningPubKey:   "",
			},
			Destination: types.Address(secpWallet.ClassicAddress.String()),
			Amount:      types.XRPCurrencyAmount(5000000),
		}

		paymentTx2 := &transaction.Payment{
			BaseTx: transaction.BaseTx{
				Account:         types.Address(secpWallet.ClassicAddress.String()),
				TransactionType: transaction.PaymentTx,
				Flags:           0x40000000,
				Fee:             types.XRPCurrencyAmount(0),
				Sequence:        470,
				SigningPubKey:   "",
			},
			Destination: types.Address(submitWallet.ClassicAddress.String()),
			Amount:      types.XRPCurrencyAmount(1000000),
		}

		return &transaction.Batch{
			BaseTx: transaction.BaseTx{
				Account:            types.Address(submitWallet.ClassicAddress.String()),
				TransactionType:    transaction.BatchTx,
				Flags:              1, // TfAllOrNothing
				LastLedgerSequence: 14973,
				NetworkID:          21336,
				Sequence:           215,
			},
			RawTransactions: []types.RawTransaction{
				{
					RawTransaction: paymentTx1.Flatten(),
				},
				{
					RawTransaction: paymentTx2.Flatten(),
				},
			},
		}
	}

	// Helper function to create batch transaction with submitter transaction
	createBatchTxWithSubmitter := func() *transaction.Batch {
		originalTx := createOriginalBatchTx()

		paymentTx3 := &transaction.Payment{
			BaseTx: transaction.BaseTx{
				Account:         types.Address(submitWallet.ClassicAddress.String()), // submitter account
				TransactionType: transaction.PaymentTx,
				Flags:           0x40000000,
				Fee:             types.XRPCurrencyAmount(0),
				Sequence:        470,
				SigningPubKey:   "",
			},
			Destination: types.Address(secpWallet.ClassicAddress.String()),
			Amount:      types.XRPCurrencyAmount(1000000),
		}

		originalTx.RawTransactions = append(originalTx.RawTransactions, types.RawTransaction{
			RawTransaction: paymentTx3.Flatten(),
		})

		return originalTx
	}

	signAndAttachBatchSigner := func(wallet Wallet, tx *transaction.Batch) {
		flatTx := tx.Flatten()
		require.NoError(t, SignMultiBatch(wallet, &flatTx, nil))
		batchSigners, err := parseBatchSignersFromFlat(flatTx)
		require.NoError(t, err)
		tx.BatchSigners = batchSigners
	}

	testCases := []struct {
		name          string
		setupTxs      func() []transaction.Batch
		expectedError error
		postCheck     func(t *testing.T, result string, err error)
	}{
		{
			name: "pass - combines valid transactions",
			setupTxs: func() []transaction.Batch {
				tx1 := createOriginalBatchTx()
				tx2 := createOriginalBatchTx()
				signAndAttachBatchSigner(edWallet, tx1)
				signAndAttachBatchSigner(secpWallet, tx2)
				return []transaction.Batch{*tx1, *tx2}
			},
			expectedError: nil,
			postCheck: func(t *testing.T, result string, _ error) {
				require.NotEmpty(t, result)

				// Decode the result to verify structure
				decoded, err := binarycodec.Decode(result)
				require.NoError(t, err)
				require.Contains(t, decoded, "BatchSigners")
			},
		},
		{
			name: "pass - sorts the signers",
			setupTxs: func() []transaction.Batch {
				tx1 := createOriginalBatchTx()
				tx2 := createOriginalBatchTx()
				signAndAttachBatchSigner(edWallet, tx1)
				signAndAttachBatchSigner(secpWallet, tx2)
				return []transaction.Batch{*tx2, *tx1} // Note: reversed order to test sorting
			},
			expectedError: nil,
			postCheck: func(t *testing.T, result string, _ error) {
				// Decode and verify that signers are sorted by account ID bytes
				decoded, err := binarycodec.Decode(result)
				require.NoError(t, err)

				batchSigners, ok := decoded["BatchSigners"].([]any)
				require.True(t, ok)
				require.Len(t, batchSigners, 2)

				// Extract the account addresses from the signers
				accounts := make([]string, len(batchSigners))
				for i, signerInterface := range batchSigners {
					signer, ok := signerInterface.(map[string]any)
					require.True(t, ok)
					batchSigner, ok := signer["BatchSigner"].(map[string]any)
					require.True(t, ok)
					account, ok := batchSigner["Account"].(string)
					require.True(t, ok)
					accounts[i] = account
				}

				_, accountID0, err := addresscodec.DecodeClassicAddressToAccountID(accounts[0])
				require.NoError(t, err)

				_, accountID1, err := addresscodec.DecodeClassicAddressToAccountID(accounts[1])
				require.NoError(t, err)

				require.Negative(t, bytes.Compare(accountID0, accountID1), "Accounts should be sorted: %v", accounts)
			},
		},
		{
			name: "pass - removes signer for Batch submitter",
			setupTxs: func() []transaction.Batch {
				originalTx := createBatchTxWithSubmitter()

				tx1 := &transaction.Batch{}
				*tx1 = *originalTx
				tx2 := &transaction.Batch{}
				*tx2 = *originalTx
				tx3 := &transaction.Batch{}
				*tx3 = *originalTx

				signAndAttachBatchSigner(edWallet, tx1)
				signAndAttachBatchSigner(secpWallet, tx2)
				signAndAttachBatchSigner(submitWallet, tx3)

				return []transaction.Batch{*tx1, *tx2, *tx3}
			},
			expectedError: nil,
			postCheck: func(t *testing.T, result string, _ error) {
				// Decode and verify that only 2 signers remain (not 3)
				decoded, err := binarycodec.Decode(result)
				require.NoError(t, err)

				batchSigners, ok := decoded["BatchSigners"].([]any)
				require.True(t, ok)
				require.Len(t, batchSigners, 2) // Should exclude the submitter's signer
			},
		},
		{
			name: "pass - removes duplicate Batch signer accounts",
			setupTxs: func() []transaction.Batch {
				tx := createOriginalBatchTx()
				signAndAttachBatchSigner(edWallet, tx)
				return []transaction.Batch{*tx, *tx}
			},
			postCheck: func(t *testing.T, result string, _ error) {
				decoded, err := binarycodec.Decode(result)
				require.NoError(t, err)
				batchSigners, ok := decoded["BatchSigners"].([]any)
				require.True(t, ok)
				require.Len(t, batchSigners, 1)
			},
		},
		{
			name: "fail - fails with no transactions provided",
			setupTxs: func() []transaction.Batch {
				return []transaction.Batch{}
			},
			expectedError: ErrNoTransactionsProvided,
		},
		{
			name: "fail - fails with no BatchSigners provided in a transaction",
			setupTxs: func() []transaction.Batch {
				tx1 := createOriginalBatchTx()
				tx2 := createOriginalBatchTx()

				// Sign only one transaction. tx2 has no BatchSigners.
				signAndAttachBatchSigner(edWallet, tx1)

				return []transaction.Batch{*tx1, *tx2}
			},
			expectedError: ErrTxMustIncludeBatchSigner,
		},
		{
			name: "fail - fails with signed inner transaction",
			setupTxs: func() []transaction.Batch {
				tx1 := createOriginalBatchTx()
				tx2 := createOriginalBatchTx()

				signAndAttachBatchSigner(edWallet, tx1)
				signAndAttachBatchSigner(secpWallet, tx2)

				// Sign the transaction completely (add TxnSignature to make it signed)
				tx1.TxnSignature = "some_signature"

				return []transaction.Batch{*tx1, *tx2}
			},
			expectedError: ErrTransactionAlreadySigned,
		},
		{
			name: "fail - fails with different outer accounts signed",
			setupTxs: func() []transaction.Batch {
				tx1 := createOriginalBatchTx()
				tx2 := createOriginalBatchTx()
				tx2.Account = edWallet.ClassicAddress

				signAndAttachBatchSigner(edWallet, tx1)
				signAndAttachBatchSigner(secpWallet, tx2)
				return []transaction.Batch{*tx1, *tx2}
			},
			expectedError: ErrBatchSignableNotEqual,
		},
		{
			name: "fail - fails with different outer sequence values signed",
			setupTxs: func() []transaction.Batch {
				tx1 := createOriginalBatchTx()
				tx2 := createOriginalBatchTx()
				tx2.Sequence++

				signAndAttachBatchSigner(edWallet, tx1)
				signAndAttachBatchSigner(secpWallet, tx2)
				return []transaction.Batch{*tx1, *tx2}
			},
			expectedError: ErrBatchSignableNotEqual,
		},
		{
			name: "fail - fails with different flags signed",
			setupTxs: func() []transaction.Batch {
				tx1 := createOriginalBatchTx()
				tx2 := createOriginalBatchTx()

				// Change flags on tx2.
				tx2.Flags = 4 // TfIndependent

				signAndAttachBatchSigner(edWallet, tx1)
				signAndAttachBatchSigner(secpWallet, tx2)
				return []transaction.Batch{*tx1, *tx2}
			},
			expectedError: ErrBatchSignableNotEqual,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			txs := tc.setupTxs()
			result, err := CombineBatchSigners(txs)
			if tc.expectedError != nil {
				require.ErrorIs(t, err, tc.expectedError)
			} else {
				require.NoError(t, err)
			}
			if tc.postCheck != nil {
				tc.postCheck(t, result, err)
			}
		})
	}
}
