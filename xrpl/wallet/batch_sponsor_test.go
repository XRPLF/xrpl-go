package wallet

import (
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	wallettypes "github.com/XRPLF/xrpl-go/xrpl/wallet/types"
	"github.com/stretchr/testify/require"
)

func TestSignMultiBatch_SponsorAndAddressEquivalence(t *testing.T) {
	outerWallet, err := FromSeed("sEd7HmQFsoyj5TAm6d98gytM9LJA1MF", "")
	require.NoError(t, err)
	sponsorWallet, err := FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)
	innerAccountWallet, err := FromSeed("sEdTCFHBquP36KursdZ17ZiuZenJZHg", "")
	require.NoError(t, err)

	outerXAddr, err := addresscodec.ClassicAddressToXAddress(outerWallet.ClassicAddress.String(), 0, false, false)
	require.NoError(t, err)
	outerTaggedXAddr, err := addresscodec.ClassicAddressToXAddress(outerWallet.ClassicAddress.String(), 42, true, false)
	require.NoError(t, err)
	outerTestnetXAddr, err := addresscodec.ClassicAddressToXAddress(outerWallet.ClassicAddress.String(), 0, false, true)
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
			name:   "self-multisigned BatchSigner with Multisign true is rejected",
			wallet: innerAccountWallet,
			opts: &SignMultiBatchOptions{
				Multisign: true,
			},
			setupInner: func(map[string]any) {},
			wantErr:    ErrBatchMultisignSelf,
		},
		{
			name:   "self-multisigned BatchSigner with equivalent X-address and classic address is rejected",
			wallet: innerAccountWallet,
			opts: &SignMultiBatchOptions{
				BatchAccount:     wallettypes.NewBatchAccount(innerAccountXAddr),
				MultisignAccount: innerAccountWallet.ClassicAddress.String(),
			},
			setupInner: func(map[string]any) {},
			wantErr:    ErrBatchMultisignSelf,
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
			name:   "outer account as inner Account is rejected",
			wallet: outerWallet,
			setupInner: func(inner map[string]any) {
				inner["Account"] = outerWallet.ClassicAddress.String()
			},
			wantErr: ErrBatchOuterAccountSigner,
		},
		{
			name:   "outer account as X-address inner Account is rejected",
			wallet: outerWallet,
			setupInner: func(inner map[string]any) {
				inner["Account"] = outerXAddr
			},
			wantErr: ErrBatchOuterAccountSigner,
		},
		{
			name:   "outer account as inner Delegate is rejected",
			wallet: outerWallet,
			setupInner: func(inner map[string]any) {
				inner["Delegate"] = outerWallet.ClassicAddress.String()
			},
			wantErr: ErrBatchOuterAccountSigner,
		},
		{
			name:   "null inner Delegate is rejected",
			wallet: innerAccountWallet,
			setupInner: func(inner map[string]any) {
				inner["Delegate"] = nil
			},
			wantErr: transaction.ErrInvalidDelegate,
		},
		{
			name:   "non-string inner Delegate is rejected",
			wallet: innerAccountWallet,
			setupInner: func(inner map[string]any) {
				inner["Delegate"] = 7
			},
			wantErr: transaction.ErrInvalidDelegate,
		},
		{
			name:   "outer account as inner Counterparty is rejected",
			wallet: outerWallet,
			setupInner: func(inner map[string]any) {
				inner["Counterparty"] = outerWallet.ClassicAddress.String()
			},
			wantErr: ErrBatchOuterAccountSigner,
		},
		{
			name:   "outer account sponsoring inner transaction is rejected",
			wallet: outerWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = outerWallet.ClassicAddress.String()
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantErr: ErrBatchOuterAccountSigner,
		},
		{
			name:   "outer account as X-address sponsoring inner transaction is rejected",
			wallet: outerWallet,
			setupInner: func(inner map[string]any) {
				inner["Sponsor"] = outerXAddr
				inner["SponsorFlags"] = types.SpfSponsorReserve
				inner["SponsorSignature"] = map[string]any{"SigningPubKey": ""}
			},
			wantErr: ErrBatchOuterAccountSigner,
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

		tx["Account"] = outerTaggedXAddr
		err = SignMultiBatch(sponsorWallet, &tx, nil)
		require.ErrorIs(t, err, ErrAddressHasTag)
		require.ErrorContains(t, err, "outer account:")

		tx["Account"] = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"
		err = SignMultiBatch(sponsorWallet, &tx, nil)
		require.ErrorIs(t, err, transaction.ErrAccountZero)
		require.ErrorIs(t, err, transaction.ErrZeroAccountID)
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

	t.Run("outer account as testnet X-address signs cleanly", func(t *testing.T) {
		tx := baseBatch(baseInner())
		tx["Account"] = outerTestnetXAddr

		require.NoError(t, SignMultiBatch(innerAccountWallet, &tx, nil))
		batchSigners, parseErr := parseBatchSignersFromFlat(tx)
		require.NoError(t, parseErr)
		require.Len(t, batchSigners, 1)
		require.Equal(t, innerAccountWallet.ClassicAddress.String(), batchSigners[0].BatchSigner.Account.String())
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
				RawTransactions: []transaction.RawTransaction{
					{RawTransaction: transaction.FlatTransaction(inner)},
					{
						RawTransaction: transaction.FlatTransaction{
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
