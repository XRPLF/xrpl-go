package wallet

import (
	"bytes"
	"slices"
	"testing"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/xrpl"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	wallettypes "github.com/XRPLF/xrpl-go/xrpl/wallet/types"
	"github.com/stretchr/testify/require"
)

func decodeCombinedBatch(t *testing.T, blob string) (transaction.FlatTransaction, []types.BatchSigner) {
	t.Helper()

	decoded, err := binarycodec.Decode(blob)
	require.NoError(t, err)

	rawTxs, ok := toMapSlice(decoded["RawTransactions"])
	require.True(t, ok, "decoded Batch must contain RawTransactions array")
	decoded["RawTransactions"] = rawTxs

	flat := transaction.FlatTransaction(decoded)
	signers, err := parseBatchSignersFromFlat(flat)
	require.NoError(t, err)
	require.NotNil(t, signers, "decoded Batch must contain BatchSigners")
	return flat, signers
}

func decodeCombinedBatchSigners(t *testing.T, blob string) []types.BatchSigner {
	t.Helper()
	_, signers := decodeCombinedBatch(t, blob)
	return signers
}

func assertStrictAccountIDOrder(t *testing.T, accounts []types.Address) {
	t.Helper()
	for i := 1; i < len(accounts); i++ {
		_, prevID, err := addresscodec.DecodeClassicAddressToAccountID(accounts[i-1].String())
		require.NoError(t, err)
		_, currID, err := addresscodec.DecodeClassicAddressToAccountID(accounts[i].String())
		require.NoError(t, err)
		require.Negative(t, bytes.Compare(prevID, currID), "accounts must be strictly sorted by AccountID bytes: %v", accounts)
	}
}

func assertValidNestedBatchSigners(t *testing.T, flatBatch transaction.FlatTransaction, bs types.BatchSigner, wantCount int) {
	t.Helper()
	require.Empty(t, bs.BatchSigner.SigningPubKey)
	require.Empty(t, bs.BatchSigner.TxnSignature)
	require.Len(t, bs.BatchSigner.Signers, wantCount)

	nestedAccounts := make([]types.Address, len(bs.BatchSigner.Signers))
	for i, s := range bs.BatchSigner.Signers {
		nestedAccounts[i] = s.SignerData.Account
		require.True(t, validateBatchV11Signature(
			t,
			flatBatch,
			bs.BatchSigner.Account.String(),
			s.SignerData.Account.String(),
			s.SignerData.SigningPubKey,
			s.SignerData.TxnSignature,
		))
	}
	assertStrictAccountIDOrder(t, nestedAccounts)
}

func cloneBatchSlice(txs []transaction.Batch) []transaction.Batch {
	cloned := slices.Clone(txs)
	for i := range cloned {
		cloned[i].BatchSigners = slices.Clone(cloned[i].BatchSigners)
		for j := range cloned[i].BatchSigners {
			cloned[i].BatchSigners[j].BatchSigner.Signers = slices.Clone(cloned[i].BatchSigners[j].BatchSigner.Signers)
		}
	}
	return cloned
}

func newTestBatch(submitter, inner1, inner2 types.Address) *transaction.Batch {
	return &transaction.Batch{
		BaseTx: transaction.BaseTx{
			Account:            submitter,
			TransactionType:    transaction.BatchTx,
			Flags:              transaction.TfAllOrNothing,
			LastLedgerSequence: 14973,
			NetworkID:          21336,
			Sequence:           215,
		},
		RawTransactions: []transaction.RawTransaction{
			{
				RawTransaction: &transaction.Payment{
					BaseTx: transaction.BaseTx{
						Account:         inner1,
						TransactionType: transaction.PaymentTx,
						Flags:           types.TfInnerBatchTxn,
						Fee:             types.XRPCurrencyAmount(0),
						Sequence:        215,
						SigningPubKey:   "",
					},
					Destination: inner2,
					Amount:      types.XRPCurrencyAmount(5000000),
				},
			},
			{
				RawTransaction: &transaction.Payment{
					BaseTx: transaction.BaseTx{
						Account:         inner2,
						TransactionType: transaction.PaymentTx,
						Flags:           types.TfInnerBatchTxn,
						Fee:             types.XRPCurrencyAmount(0),
						Sequence:        470,
						SigningPubKey:   "",
					},
					Destination: submitter,
					Amount:      types.XRPCurrencyAmount(1000000),
				},
			},
		},
	}
}

func signAndAttachBatchSigner(t *testing.T, w Wallet, tx *transaction.Batch, opts *SignMultiBatchOptions) {
	t.Helper()
	flatTx := tx.Flatten()
	require.NoError(t, SignMultiBatch(w, &flatTx, opts))
	batchSigners, err := parseBatchSignersFromFlat(flatTx)
	require.NoError(t, err)
	tx.BatchSigners = batchSigners
}

func singleBatchSigner(account types.Address, pubKey, sig string) types.BatchSigner {
	return types.BatchSigner{
		BatchSigner: types.BatchSignerData{
			Account:       account,
			SigningPubKey: pubKey,
			TxnSignature:  sig,
		},
	}
}

func multiBatchSigner(account types.Address, signers ...types.Signer) types.BatchSigner {
	return types.BatchSigner{
		BatchSigner: types.BatchSignerData{
			Account: account,
			Signers: signers,
		},
	}
}

func nestedSigner(account types.Address, pubKey, sig string) types.Signer {
	return types.Signer{
		SignerData: types.SignerData{
			Account:       account,
			SigningPubKey: pubKey,
			TxnSignature:  sig,
		},
	}
}

type changingFlattenableTx struct {
	txType transaction.TxType
	calls  int
	first  transaction.FlatTransaction
	later  transaction.FlatTransaction
}

func (c *changingFlattenableTx) TxType() transaction.TxType {
	return c.txType
}

func (c *changingFlattenableTx) Flatten() transaction.FlatTransaction {
	c.calls++
	if c.calls == 1 {
		return c.first
	}
	return c.later
}

func TestCombineBatchSigners(t *testing.T) {
	t.Parallel()

	edWallet, err := FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)
	secpWallet, err := FromSeed("spkcsko6Ag3RbCSVXV2FJ8Pd4Zac1", "")
	require.NoError(t, err)
	submitWallet, err := FromSeed("sEd7HmQFsoyj5TAm6d98gytM9LJA1MF", "")
	require.NoError(t, err)
	regularKeyWallet, err := FromSeed("sEdTCFHBquP36KursdZ17ZiuZenJZHg", "")
	require.NoError(t, err)

	createOriginalBatchTx := func() *transaction.Batch {
		return newTestBatch(submitWallet.ClassicAddress, edWallet.ClassicAddress, secpWallet.ClassicAddress)
	}

	t.Run("combines valid transactions", func(t *testing.T) {
		t.Parallel()
		tx1 := createOriginalBatchTx()
		tx2 := createOriginalBatchTx()
		signAndAttachBatchSigner(t, edWallet, tx1, nil)
		signAndAttachBatchSigner(t, secpWallet, tx2, nil)

		result, err := CombineBatchSigners([]transaction.Batch{*tx1, *tx2})
		require.NoError(t, err)
		require.NotEmpty(t, result)
		require.Len(t, decodeCombinedBatchSigners(t, result), 2)
	})

	t.Run("sorts signers by decoded AccountID bytes", func(t *testing.T) {
		t.Parallel()
		tx1 := createOriginalBatchTx()
		tx2 := createOriginalBatchTx()
		signAndAttachBatchSigner(t, edWallet, tx1, nil)
		signAndAttachBatchSigner(t, secpWallet, tx2, nil)

		result, err := CombineBatchSigners([]transaction.Batch{*tx2, *tx1})
		require.NoError(t, err)
		batchSigners := decodeCombinedBatchSigners(t, result)
		require.Len(t, batchSigners, 2)
		assertStrictAccountIDOrder(t, []types.Address{
			batchSigners[0].BatchSigner.Account,
			batchSigners[1].BatchSigner.Account,
		})
	})

	t.Run("removes signer for Batch submitter", func(t *testing.T) {
		t.Parallel()
		withSubmitter := func() *transaction.Batch {
			tx := createOriginalBatchTx()
			tx.RawTransactions = append(tx.RawTransactions, transaction.RawTransaction{
				RawTransaction: &transaction.Payment{
					BaseTx: transaction.BaseTx{
						Account:         submitWallet.ClassicAddress,
						TransactionType: transaction.PaymentTx,
						Flags:           types.TfInnerBatchTxn,
						Fee:             types.XRPCurrencyAmount(0),
						Sequence:        470,
						SigningPubKey:   "",
					},
					Destination: secpWallet.ClassicAddress,
					Amount:      types.XRPCurrencyAmount(1000000),
				},
			})
			return tx
		}

		tx1, tx2, tx3 := withSubmitter(), withSubmitter(), withSubmitter()
		signAndAttachBatchSigner(t, edWallet, tx1, nil)
		signAndAttachBatchSigner(t, secpWallet, tx2, nil)
		tx3.BatchSigners = []types.BatchSigner{
			singleBatchSigner(submitWallet.ClassicAddress, submitWallet.PublicKey, "AABB"),
		}

		result, err := CombineBatchSigners([]transaction.Batch{*tx1, *tx2, *tx3})
		require.NoError(t, err)
		require.Len(t, decodeCombinedBatchSigners(t, result), 2)
	})

	t.Run("removes duplicate Batch signer accounts", func(t *testing.T) {
		t.Parallel()
		tx := createOriginalBatchTx()
		signAndAttachBatchSigner(t, edWallet, tx, nil)

		result, err := CombineBatchSigners([]transaction.Batch{*tx, *tx})
		require.NoError(t, err)
		require.Len(t, decodeCombinedBatchSigners(t, result), 1)
	})

	t.Run("filters submitter and deduplicates single-signed signers by decoded AccountID", func(t *testing.T) {
		t.Parallel()
		edXAddr, err := addresscodec.ClassicAddressToXAddress(edWallet.ClassicAddress.String(), 0, false, false)
		require.NoError(t, err)
		submitXAddr, err := addresscodec.ClassicAddressToXAddress(submitWallet.ClassicAddress.String(), 0, false, false)
		require.NoError(t, err)

		tx1 := createOriginalBatchTx()
		signAndAttachBatchSigner(t, edWallet, tx1, nil)

		tx2 := createOriginalBatchTx()
		signAndAttachBatchSigner(t, regularKeyWallet, tx2, &SignMultiBatchOptions{
			BatchAccount: wallettypes.NewBatchAccount(edXAddr),
		})
		tx2.BatchSigners[0].BatchSigner.Account = types.Address(edXAddr)

		tx3 := createOriginalBatchTx()
		tx3.BatchSigners = []types.BatchSigner{singleBatchSigner(types.Address(submitXAddr), submitWallet.PublicKey, "CCDD")}

		result, err := CombineBatchSigners([]transaction.Batch{*tx1, *tx2, *tx3})
		require.NoError(t, err)
		batchSigners := decodeCombinedBatchSigners(t, result)
		require.Len(t, batchSigners, 1)
		require.Equal(t, edWallet.ClassicAddress, batchSigners[0].BatchSigner.Account)
		require.Equal(t, edWallet.PublicKey, batchSigners[0].BatchSigner.SigningPubKey)
	})

	t.Run("combines fragments with equivalent classic and untagged X-addresses", func(t *testing.T) {
		t.Parallel()
		submitXAddr, err := addresscodec.ClassicAddressToXAddress(submitWallet.ClassicAddress.String(), 0, false, false)
		require.NoError(t, err)

		tx1 := createOriginalBatchTx()
		signAndAttachBatchSigner(t, edWallet, tx1, nil)

		tx2 := createOriginalBatchTx()
		tx2.Account = types.Address(submitXAddr)
		signAndAttachBatchSigner(t, secpWallet, tx2, nil)

		blob, err := CombineBatchSigners([]transaction.Batch{*tx1, *tx2})
		require.NoError(t, err)

		decodedBatch, batchSigners := decodeCombinedBatch(t, blob)
		require.Equal(t, submitWallet.ClassicAddress.String(), decodedBatch["Account"])
		require.Len(t, batchSigners, 2)
	})

	t.Run("round-trips untagged testnet X-address outer Account", func(t *testing.T) {
		t.Parallel()
		submitTestnetXAddr, err := addresscodec.ClassicAddressToXAddress(submitWallet.ClassicAddress.String(), 0, false, true)
		require.NoError(t, err)

		tx1 := createOriginalBatchTx()
		tx1.Account = types.Address(submitTestnetXAddr)
		signAndAttachBatchSigner(t, edWallet, tx1, nil)

		tx2 := createOriginalBatchTx()
		signAndAttachBatchSigner(t, secpWallet, tx2, nil)

		blob, err := CombineBatchSigners([]transaction.Batch{*tx1, *tx2})
		require.NoError(t, err)

		decodedBatch, batchSigners := decodeCombinedBatch(t, blob)
		require.Equal(t, submitWallet.ClassicAddress.String(), decodedBatch["Account"])
		require.Len(t, batchSigners, 2)
	})

	t.Run("combines typed and flat fragments with explicit zero inner fees", func(t *testing.T) {
		t.Parallel()
		typedFrag := createOriginalBatchTx()
		signAndAttachBatchSigner(t, edWallet, typedFrag, nil)

		flatFrag := createOriginalBatchTx()
		for i, rawTx := range flatFrag.RawTransactions {
			inner := rawTx.RawTransaction.Flatten()
			inner["Fee"] = "0"
			flatFrag.RawTransactions[i] = transaction.RawTransaction{RawTransaction: inner}
		}
		signAndAttachBatchSigner(t, secpWallet, flatFrag, nil)

		blob, err := CombineBatchSigners([]transaction.Batch{*typedFrag, *flatFrag})
		require.NoError(t, err)

		decodedBatch, batchSigners := decodeCombinedBatch(t, blob)
		require.Len(t, batchSigners, 2)

		rawTxs := decodedBatch["RawTransactions"].([]map[string]any)
		for _, entry := range rawTxs {
			inner := entry["RawTransaction"].(map[string]any)
			require.Equal(t, "0", inner["Fee"])
		}
		for _, bs := range batchSigners {
			require.True(t, validateBatchV11Signature(
				t,
				decodedBatch,
				bs.BatchSigner.Account.String(),
				"",
				bs.BatchSigner.SigningPubKey,
				bs.BatchSigner.TxnSignature,
			))
		}
	})

	t.Run("combines autofilled flat fragments and verifies signatures against decoded blob", func(t *testing.T) {
		t.Parallel()
		baseBatch := createOriginalBatchTx()
		for _, rawTx := range baseBatch.RawTransactions {
			p := rawTx.RawTransaction.(*transaction.Payment)
			p.Sequence = 0
		}

		autofilled := baseBatch.Flatten()
		sequences := map[string]uint32{
			edWallet.ClassicAddress.String():   215,
			secpWallet.ClassicAddress.String(): 470,
		}
		err := clientinternal.AutofillBatchRawTransactions(autofilled, func(account string) (uint32, error) {
			return sequences[account], nil
		})
		require.NoError(t, err)

		signAutofilledFragment := func(w Wallet) transaction.Batch {
			t.Helper()
			signedFlat := transaction.FlatTransaction(clientinternal.CloneTransaction(autofilled))
			require.NoError(t, SignMultiBatch(w, &signedFlat, nil))
			signers, parseErr := parseBatchSignersFromFlat(signedFlat)
			require.NoError(t, parseErr)

			rawTxs := signedFlat["RawTransactions"].([]map[string]any)
			frag := *baseBatch
			frag.RawTransactions = make([]transaction.RawTransaction, len(rawTxs))
			for i, entry := range rawTxs {
				frag.RawTransactions[i] = transaction.RawTransaction{
					RawTransaction: transaction.FlatTransaction(entry["RawTransaction"].(map[string]any)),
				}
			}
			frag.BatchSigners = signers
			return frag
		}

		frag1 := signAutofilledFragment(edWallet)
		frag2 := signAutofilledFragment(secpWallet)

		blob, err := CombineBatchSigners([]transaction.Batch{frag1, frag2})
		require.NoError(t, err)

		decodedBatch, batchSigners := decodeCombinedBatch(t, blob)
		require.Len(t, batchSigners, 2)

		rawTxs := decodedBatch["RawTransactions"].([]map[string]any)
		require.Equal(t, uint32(215), rawTxs[0]["RawTransaction"].(map[string]any)["Sequence"])
		require.Equal(t, uint32(470), rawTxs[1]["RawTransaction"].(map[string]any)["Sequence"])
		for _, entry := range rawTxs {
			require.Equal(t, "0", entry["RawTransaction"].(map[string]any)["Fee"])
		}
		for _, bs := range batchSigners {
			require.True(t, validateBatchV11Signature(
				t,
				decodedBatch,
				bs.BatchSigner.Account.String(),
				"",
				bs.BatchSigner.SigningPubKey,
				bs.BatchSigner.TxnSignature,
			))
		}
	})

	t.Run("encodes the same inner snapshots used for signature verification", func(t *testing.T) {
		t.Parallel()
		frag := createOriginalBatchTx()
		signAndAttachBatchSigner(t, edWallet, frag, nil)

		verifiedInner := frag.RawTransactions[0].RawTransaction.Flatten()
		mutatedInner := transaction.FlatTransaction(clientinternal.CloneTransaction(verifiedInner))
		mutatedInner["Amount"] = "9999999"

		flattener := &changingFlattenableTx{
			txType: transaction.PaymentTx,
			first:  verifiedInner,
			later:  mutatedInner,
		}
		frag.RawTransactions[0] = transaction.RawTransaction{RawTransaction: flattener}

		blob, err := CombineBatchSigners([]transaction.Batch{*frag})
		require.NoError(t, err)
		require.Equal(t, 1, flattener.calls)

		decodedBatch, batchSigners := decodeCombinedBatch(t, blob)
		require.Len(t, batchSigners, 1)
		rawTxs := decodedBatch["RawTransactions"].([]map[string]any)
		require.Equal(t, verifiedInner["Amount"], rawTxs[0]["RawTransaction"].(map[string]any)["Amount"])
		require.True(t, validateBatchV11Signature(
			t,
			decodedBatch,
			batchSigners[0].BatchSigner.Account.String(),
			"",
			batchSigners[0].BatchSigner.SigningPubKey,
			batchSigners[0].BatchSigner.TxnSignature,
		))
	})

	t.Run("omits BatchSigners when fragments only contain the outer submitter", func(t *testing.T) {
		t.Parallel()
		submitterOnly := createOriginalBatchTx()
		submitterOnly.BatchSigners = []types.BatchSigner{
			singleBatchSigner(submitWallet.ClassicAddress, submitWallet.PublicKey, "AABB"),
		}

		blob, err := CombineBatchSigners([]transaction.Batch{*submitterOnly})
		require.NoError(t, err)

		decoded, err := binarycodec.Decode(blob)
		require.NoError(t, err)
		_, hasBatchSigners := decoded["BatchSigners"]
		require.False(t, hasBatchSigners)
	})

	t.Run("rejects stale typed inner structs after Autofill signed different inner sequences", func(t *testing.T) {
		t.Parallel()
		staleBatch := createOriginalBatchTx()
		for _, rawTx := range staleBatch.RawTransactions {
			p := rawTx.RawTransaction.(*transaction.Payment)
			p.Sequence = 0
		}

		autofilled := staleBatch.Flatten()
		sequences := map[string]uint32{
			edWallet.ClassicAddress.String():   215,
			secpWallet.ClassicAddress.String(): 470,
		}
		require.NoError(t, clientinternal.AutofillBatchRawTransactions(autofilled, func(account string) (uint32, error) {
			return sequences[account], nil
		}))

		signedFlat := transaction.FlatTransaction(clientinternal.CloneTransaction(autofilled))
		require.NoError(t, SignMultiBatch(edWallet, &signedFlat, nil))
		signers, err := parseBatchSignersFromFlat(signedFlat)
		require.NoError(t, err)

		staleFrag := *staleBatch
		staleFrag.BatchSigners = signers

		blob, err := CombineBatchSigners([]transaction.Batch{staleFrag})
		require.ErrorIs(t, err, ErrInvalidBatchSignature)
		require.ErrorContains(t, err, "batch fragment 0")
		require.Empty(t, blob)
	})
}

func TestCombineBatchSigners_RejectsInvalidInput(t *testing.T) {
	t.Parallel()

	edWallet, err := FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)
	secpWallet, err := FromSeed("spkcsko6Ag3RbCSVXV2FJ8Pd4Zac1", "")
	require.NoError(t, err)
	submitWallet, err := FromSeed("sEd7HmQFsoyj5TAm6d98gytM9LJA1MF", "")
	require.NoError(t, err)

	edXAddr, err := addresscodec.ClassicAddressToXAddress(edWallet.ClassicAddress.String(), 0, false, false)
	require.NoError(t, err)
	taggedEdXAddr, err := addresscodec.ClassicAddressToXAddress(edWallet.ClassicAddress.String(), 0, true, false)
	require.NoError(t, err)
	taggedSubmitXAddr, err := addresscodec.ClassicAddressToXAddress(submitWallet.ClassicAddress.String(), 42, true, false)
	require.NoError(t, err)

	withSigners := func(signers ...types.BatchSigner) transaction.Batch {
		tx := newTestBatch(submitWallet.ClassicAddress, edWallet.ClassicAddress, secpWallet.ClassicAddress)
		tx.BatchSigners = signers
		return *tx
	}

	unsignedTx := *newTestBatch(submitWallet.ClassicAddress, edWallet.ClassicAddress, secpWallet.ClassicAddress)

	signedEd := newTestBatch(submitWallet.ClassicAddress, edWallet.ClassicAddress, secpWallet.ClassicAddress)
	signAndAttachBatchSigner(t, edWallet, signedEd, nil)

	multisignedEdX := newTestBatch(submitWallet.ClassicAddress, edWallet.ClassicAddress, secpWallet.ClassicAddress)
	signAndAttachBatchSigner(t, secpWallet, multisignedEdX, &SignMultiBatchOptions{
		BatchAccount: wallettypes.NewBatchAccount(edXAddr),
		Multisign:    true,
	})
	multisignedEdX.BatchSigners[0].BatchSigner.Account = types.Address(edXAddr)

	signedSecp := newTestBatch(submitWallet.ClassicAddress, edWallet.ClassicAddress, secpWallet.ClassicAddress)
	signAndAttachBatchSigner(t, secpWallet, signedSecp, nil)

	alreadySigned := *signedEd
	alreadySigned.TxnSignature = "some_signature"

	diffAccount := newTestBatch(submitWallet.ClassicAddress, edWallet.ClassicAddress, secpWallet.ClassicAddress)
	diffAccount.Account = edWallet.ClassicAddress
	signAndAttachBatchSigner(t, secpWallet, diffAccount, nil)

	diffSeq := newTestBatch(submitWallet.ClassicAddress, edWallet.ClassicAddress, secpWallet.ClassicAddress)
	diffSeq.Sequence++
	signAndAttachBatchSigner(t, secpWallet, diffSeq, nil)

	diffFlags := newTestBatch(submitWallet.ClassicAddress, edWallet.ClassicAddress, secpWallet.ClassicAddress)
	diffFlags.Flags = 4 // TfIndependent
	signAndAttachBatchSigner(t, secpWallet, diffFlags, nil)

	mixedSingleAndMulti := singleBatchSigner(edWallet.ClassicAddress, edWallet.PublicKey, "AABB")
	mixedSingleAndMulti.BatchSigner.Signers = []types.Signer{nestedSigner(secpWallet.ClassicAddress, secpWallet.PublicKey, "CCDD")}

	taggedOuterFirst := withSigners(singleBatchSigner(edWallet.ClassicAddress, edWallet.PublicKey, "AABB"))
	taggedOuterFirst.Account = types.Address(taggedSubmitXAddr)

	taggedOuterSecond := withSigners(singleBatchSigner(secpWallet.ClassicAddress, secpWallet.PublicKey, "CCDD"))
	taggedOuterSecond.Account = types.Address(taggedSubmitXAddr)

	zeroOuter := withSigners(singleBatchSigner(edWallet.ClassicAddress, edWallet.PublicKey, "AABB"))
	zeroOuter.Account = "rrrrrrrrrrrrrrrrrrrrrhoLvTp"

	testCases := []struct {
		name           string
		txs            []transaction.Batch
		expectedError  error
		expectedError2 error
		errContains    string
	}{
		{
			name: "incompatible single-signed then multisigned fragments for same account",
			txs: []transaction.Batch{
				*signedEd,
				withSigners(multiBatchSigner(edWallet.ClassicAddress, nestedSigner(secpWallet.ClassicAddress, secpWallet.PublicKey, "AABB"))),
			},
			expectedError: ErrIncompatibleBatchSigners,
			errContains:   "batch fragment 1",
		},
		{
			name: "incompatible multisigned then single-signed fragments across classic and X-address",
			txs: []transaction.Batch{
				*multisignedEdX,
				*signedEd,
			},
			expectedError: ErrIncompatibleBatchSigners,
			errContains:   "batch fragment 1",
		},
		{
			name:          "invalid single-signed BatchSigner signature",
			txs:           []transaction.Batch{withSigners(singleBatchSigner(edWallet.ClassicAddress, edWallet.PublicKey, "AABB"))},
			expectedError: ErrInvalidBatchSignature,
			errContains:   "batch fragment 0",
		},
		{
			name: "valid single-signed signature with mismatched BatchSigner Account",
			txs: []transaction.Batch{withSigners(singleBatchSigner(
				secpWallet.ClassicAddress,
				signedEd.BatchSigners[0].BatchSigner.SigningPubKey,
				signedEd.BatchSigners[0].BatchSigner.TxnSignature,
			))},
			expectedError: ErrInvalidBatchSignature,
			errContains:   "batch fragment 0",
		},
		{
			name:           "malformed public key on single-signed BatchSigner wraps ErrInvalidPublicKeyFormat",
			txs:            []transaction.Batch{withSigners(singleBatchSigner(edWallet.ClassicAddress, "NOT_A_VALID_KEY", "AABB"))},
			expectedError:  ErrInvalidBatchSignature,
			expectedError2: keypairs.ErrInvalidPublicKeyFormat,
			errContains:    "batch fragment 0",
		},
		{
			name: "valid single-signed fragment followed by invalid duplicate signature",
			txs: []transaction.Batch{
				*signedEd,
				withSigners(singleBatchSigner(edWallet.ClassicAddress, edWallet.PublicKey, "AABB")),
			},
			expectedError: ErrInvalidBatchSignature,
			errContains:   "batch fragment 1",
		},
		{
			name:          "invalid nested multisigner signature",
			txs:           []transaction.Batch{withSigners(multiBatchSigner(edWallet.ClassicAddress, nestedSigner(secpWallet.ClassicAddress, secpWallet.PublicKey, "AABB")))},
			expectedError: ErrInvalidBatchSignature,
			errContains:   "batch fragment 0",
		},
		{
			name: "valid nested multisigner signature with mismatched nested Signer Account",
			txs: []transaction.Batch{withSigners(multiBatchSigner(
				edWallet.ClassicAddress,
				nestedSigner(
					submitWallet.ClassicAddress,
					multisignedEdX.BatchSigners[0].BatchSigner.Signers[0].SignerData.SigningPubKey,
					multisignedEdX.BatchSigners[0].BatchSigner.Signers[0].SignerData.TxnSignature,
				),
			))},
			expectedError: ErrInvalidBatchSignature,
			errContains:   "batch fragment 0",
		},
		{
			name: "valid multisigned fragment followed by invalid duplicate nested signature",
			txs: []transaction.Batch{
				*multisignedEdX,
				withSigners(multiBatchSigner(edWallet.ClassicAddress, nestedSigner(secpWallet.ClassicAddress, secpWallet.PublicKey, "AABB"))),
			},
			expectedError: ErrInvalidBatchSignature,
			errContains:   "batch fragment 1",
		},
		{
			name:          "single BatchSigner mixing single-signed fields and nested Signers",
			txs:           []transaction.Batch{withSigners(mixedSingleAndMulti)},
			expectedError: ErrIncompatibleBatchSigners,
		},
		{
			name:          "BatchSigner with neither single-signed fields nor nested Signers",
			txs:           []transaction.Batch{withSigners(singleBatchSigner(edWallet.ClassicAddress, "", ""))},
			expectedError: xrpl.ErrInvalidSigner,
		},
		{
			name:          "single-signed BatchSigner missing TxnSignature",
			txs:           []transaction.Batch{withSigners(singleBatchSigner(edWallet.ClassicAddress, edWallet.PublicKey, ""))},
			expectedError: xrpl.ErrInvalidSigner,
		},
		{
			name:          "single-signed BatchSigner missing SigningPubKey",
			txs:           []transaction.Batch{withSigners(singleBatchSigner(edWallet.ClassicAddress, "", "AABB"))},
			expectedError: xrpl.ErrInvalidSigner,
		},
		{
			name:          "nested Signer missing TxnSignature",
			txs:           []transaction.Batch{withSigners(multiBatchSigner(edWallet.ClassicAddress, nestedSigner(secpWallet.ClassicAddress, secpWallet.PublicKey, "")))},
			expectedError: xrpl.ErrInvalidSigner,
			errContains:   edWallet.ClassicAddress.String(),
		},
		{
			name:          "nested Signer missing SigningPubKey",
			txs:           []transaction.Batch{withSigners(multiBatchSigner(edWallet.ClassicAddress, nestedSigner(secpWallet.ClassicAddress, "", "AABB")))},
			expectedError: xrpl.ErrInvalidSigner,
		},
		{
			name:          "tagged X-address on BatchSigner Account",
			txs:           []transaction.Batch{withSigners(singleBatchSigner(types.Address(taggedEdXAddr), edWallet.PublicKey, "AABB"))},
			expectedError: ErrAddressHasTag,
		},
		{
			name:          "zero account on nested Signer Account",
			txs:           []transaction.Batch{withSigners(multiBatchSigner(edWallet.ClassicAddress, nestedSigner("rrrrrrrrrrrrrrrrrrrrrhoLvTp", secpWallet.PublicKey, "AABB")))},
			expectedError: transaction.ErrSignerAccountZero,
		},
		{
			name:          "nested Signer matching BatchSigner Account (self-multisign)",
			txs:           []transaction.Batch{withSigners(multiBatchSigner(types.Address(edXAddr), nestedSigner(edWallet.ClassicAddress, edWallet.PublicKey, "AABB")))},
			expectedError: ErrBatchMultisignSelf,
			errContains:   edWallet.ClassicAddress.String(),
		},
		{
			name:          "invalid nested Signer Account",
			txs:           []transaction.Batch{withSigners(multiBatchSigner(edWallet.ClassicAddress, nestedSigner("not-an-address", secpWallet.PublicKey, "AABB")))},
			expectedError: xrpl.ErrInvalidSigner,
			errContains:   edWallet.ClassicAddress.String(),
		},
		{
			name:          "no transactions provided",
			txs:           []transaction.Batch{},
			expectedError: ErrNoTransactionsProvided,
		},
		{
			name:          "no BatchSigners provided in a transaction",
			txs:           []transaction.Batch{*signedEd, unsignedTx},
			expectedError: ErrTxMustIncludeBatchSigner,
			errContains:   "batch fragment 1",
		},
		{
			name:          "outer transaction already signed",
			txs:           []transaction.Batch{alreadySigned, *signedSecp},
			expectedError: ErrTransactionAlreadySigned,
		},
		{
			name:          "different outer accounts signed",
			txs:           []transaction.Batch{*signedEd, *diffAccount},
			expectedError: ErrBatchSignableNotEqual,
			errContains:   "batch fragment 1",
		},
		{
			name:          "different outer sequence values signed",
			txs:           []transaction.Batch{*signedEd, *diffSeq},
			expectedError: ErrBatchSignableNotEqual,
		},
		{
			name:          "tagged X-address outer Account on first fragment",
			txs:           []transaction.Batch{taggedOuterFirst},
			expectedError: ErrAddressHasTag,
		},
		{
			name:          "tagged X-address outer Account on subsequent fragment",
			txs:           []transaction.Batch{*signedEd, taggedOuterSecond},
			expectedError: ErrAddressHasTag,
		},
		{
			name:          "ACCOUNT_ZERO outer Account",
			txs:           []transaction.Batch{zeroOuter},
			expectedError: transaction.ErrAccountZero,
		},
		{
			name:          "different flags signed",
			txs:           []transaction.Batch{*signedEd, *diffFlags},
			expectedError: ErrBatchSignableNotEqual,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result, err := CombineBatchSigners(tc.txs)
			require.ErrorIs(t, err, tc.expectedError)
			if tc.expectedError2 != nil {
				require.ErrorIs(t, err, tc.expectedError2)
			}
			if tc.errContains != "" {
				require.ErrorContains(t, err, tc.errContains)
			}
			require.Empty(t, result)
		})
	}
}

func TestCombineBatchSigners_MergesNestedSigners(t *testing.T) {
	t.Parallel()

	submitWallet, err := FromSeed("sEd7HmQFsoyj5TAm6d98gytM9LJA1MF", "")
	require.NoError(t, err)
	innerAccountWallet, err := FromSeed("sEdStM1pngFcLQqVfH3RQcg2Qr6ov9e", "")
	require.NoError(t, err)
	otherInnerWallet, err := FromSeed("spkcsko6Ag3RbCSVXV2FJ8Pd4Zac1", "")
	require.NoError(t, err)
	multisignerA, err := FromSeed("sEdTCFHBquP36KursdZ17ZiuZenJZHg", "")
	require.NoError(t, err)
	multisignerB, err := FromSeed(counterpartySecp256k1Seed, "")
	require.NoError(t, err)

	newBatch := func() *transaction.Batch {
		return newTestBatch(submitWallet.ClassicAddress, innerAccountWallet.ClassicAddress, otherInnerWallet.ClassicAddress)
	}
	multisigOpts := &SignMultiBatchOptions{
		BatchAccount: wallettypes.NewBatchAccount(innerAccountWallet.ClassicAddress.String()),
		Multisign:    true,
	}

	t.Run("merges multisigned fragments alongside single-signed account and sorts outer and nested signers", func(t *testing.T) {
		t.Parallel()
		// Order multisigners descending by AccountID bytes to prove nested sorting.
		_, idA, err := addresscodec.DecodeClassicAddressToAccountID(multisignerA.ClassicAddress.String())
		require.NoError(t, err)
		_, idB, err := addresscodec.DecodeClassicAddressToAccountID(multisignerB.ClassicAddress.String())
		require.NoError(t, err)
		firstSigner, secondSigner := multisignerA, multisignerB
		if bytes.Compare(idA, idB) < 0 {
			firstSigner, secondSigner = multisignerB, multisignerA
		}

		frag1 := newBatch()
		signAndAttachBatchSigner(t, firstSigner, frag1, multisigOpts)
		frag2 := newBatch()
		signAndAttachBatchSigner(t, secondSigner, frag2, multisigOpts)
		frag3 := newBatch()
		signAndAttachBatchSigner(t, otherInnerWallet, frag3, nil)

		input := []transaction.Batch{*frag1, *frag3, *frag2}
		before := cloneBatchSlice(input)

		blob, err := CombineBatchSigners(input)
		require.NoError(t, err)
		require.Equal(t, before, input, "input slice must not be mutated")

		decodedBatch, batchSigners := decodeCombinedBatch(t, blob)
		require.Len(t, batchSigners, 2)
		assertStrictAccountIDOrder(t, []types.Address{
			batchSigners[0].BatchSigner.Account,
			batchSigners[1].BatchSigner.Account,
		})

		var multisigEntry *types.BatchSigner
		for i := range batchSigners {
			if batchSigners[i].BatchSigner.Account == innerAccountWallet.ClassicAddress {
				multisigEntry = &batchSigners[i]
				break
			}
		}
		require.NotNil(t, multisigEntry)
		assertValidNestedBatchSigners(t, decodedBatch, *multisigEntry, 2)
	})

	t.Run("normalizes X-addresses, deduplicates nested signers first-input-wins, and excludes submitter X-address", func(t *testing.T) {
		t.Parallel()
		innerXAddr, err := addresscodec.ClassicAddressToXAddress(innerAccountWallet.ClassicAddress.String(), 0, false, true)
		require.NoError(t, err)
		signerAXAddr, err := addresscodec.ClassicAddressToXAddress(multisignerA.ClassicAddress.String(), 0, false, false)
		require.NoError(t, err)
		signerBXAddr, err := addresscodec.ClassicAddressToXAddress(multisignerB.ClassicAddress.String(), 0, false, true)
		require.NoError(t, err)
		submitXAddr, err := addresscodec.ClassicAddressToXAddress(submitWallet.ClassicAddress.String(), 0, false, false)
		require.NoError(t, err)

		frag1 := newBatch()
		signAndAttachBatchSigner(t, multisignerA, frag1, multisigOpts)

		// Sign a duplicate nested entry for multisignerA with a distinct keypair (e.g. regular key)
		// to verify both signatures validate while first-input-wins retains multisignerA's key.
		dupFragA := newBatch()
		signAndAttachBatchSigner(t, otherInnerWallet, dupFragA, &SignMultiBatchOptions{
			BatchAccount:     wallettypes.NewBatchAccount(innerAccountWallet.ClassicAddress.String()),
			MultisignAccount: multisignerA.ClassicAddress.String(),
		})
		dupSigA := dupFragA.BatchSigners[0].BatchSigner.Signers[0].SignerData

		frag2 := newBatch()
		signAndAttachBatchSigner(t, multisignerB, frag2, multisigOpts)
		sigB := frag2.BatchSigners[0].BatchSigner.Signers[0].SignerData
		frag2.BatchSigners = []types.BatchSigner{
			multiBatchSigner(
				types.Address(innerXAddr),
				nestedSigner(types.Address(signerAXAddr), dupSigA.SigningPubKey, dupSigA.TxnSignature),
				nestedSigner(types.Address(signerBXAddr), sigB.SigningPubKey, sigB.TxnSignature),
			),
		}

		frag3 := newBatch()
		frag3.BatchSigners = []types.BatchSigner{
			multiBatchSigner(types.Address(submitXAddr), nestedSigner(multisignerA.ClassicAddress, multisignerA.PublicKey, "CCDD")),
		}

		blob, err := CombineBatchSigners([]transaction.Batch{*frag1, *frag2, *frag3})
		require.NoError(t, err)

		decodedBatch, batchSigners := decodeCombinedBatch(t, blob)
		require.Len(t, batchSigners, 1)
		require.Equal(t, innerAccountWallet.ClassicAddress, batchSigners[0].BatchSigner.Account)
		foundA := false
		for _, s := range batchSigners[0].BatchSigner.Signers {
			if s.SignerData.Account == multisignerA.ClassicAddress {
				foundA = true
				require.Equal(t, multisignerA.PublicKey, s.SignerData.SigningPubKey, "first-input signature must win on duplicate nested signer")
			}
		}
		require.True(t, foundA, "multisignerA must be present in combined nested signers")
		assertValidNestedBatchSigners(t, decodedBatch, batchSigners[0], 2)
	})

	t.Run("merges multisigned fragments for co-signed inner Sponsor", func(t *testing.T) {
		t.Parallel()
		sponsorAccount := types.Address("r9cZA1mLK5R5Am25ArfXFmqgNwjZgnfk59")
		emptyPubKey := ""
		newSponsoredBatch := func() *transaction.Batch {
			return &transaction.Batch{
				BaseTx: transaction.BaseTx{
					Account:         submitWallet.ClassicAddress,
					TransactionType: transaction.BatchTx,
					Flags:           transaction.TfAllOrNothing,
					Sequence:        5,
				},
				RawTransactions: []transaction.RawTransaction{
					{
						RawTransaction: &transaction.Payment{
							BaseTx: transaction.BaseTx{
								Account:          submitWallet.ClassicAddress,
								TransactionType:  transaction.PaymentTx,
								Flags:            types.TfInnerBatchTxn,
								Fee:              types.XRPCurrencyAmount(0),
								Sequence:         6,
								SigningPubKey:    "",
								Sponsor:          sponsorAccount,
								SponsorFlags:     types.SpfSponsorReserve,
								SponsorSignature: &types.SponsorSignature{SigningPubKey: &emptyPubKey},
							},
							Destination: otherInnerWallet.ClassicAddress,
							Amount:      types.XRPCurrencyAmount(1),
						},
					},
					{
						RawTransaction: &transaction.Payment{
							BaseTx: transaction.BaseTx{
								Account:         submitWallet.ClassicAddress,
								TransactionType: transaction.PaymentTx,
								Flags:           types.TfInnerBatchTxn,
								Fee:             types.XRPCurrencyAmount(0),
								Sequence:        7,
								SigningPubKey:   "",
							},
							Destination: otherInnerWallet.ClassicAddress,
							Amount:      types.XRPCurrencyAmount(2),
						},
					},
				},
			}
		}

		signSponsorBatchFragment := func(signer Wallet, batch *transaction.Batch) {
			t.Helper()
			payload, payloadErr := wallettypes.FromBatchTransaction(batch)
			require.NoError(t, payloadErr)
			msg, encErr := encodeBatchSigningMessage(payload, sponsorAccount.String(), signer.ClassicAddress.String())
			require.NoError(t, encErr)
			sig, signErr := keypairs.Sign(msg, signer.PrivateKey)
			require.NoError(t, signErr)
			batch.BatchSigners = []types.BatchSigner{
				multiBatchSigner(sponsorAccount, nestedSigner(signer.ClassicAddress, signer.PublicKey, sig)),
			}
		}

		frag1 := newSponsoredBatch()
		signSponsorBatchFragment(multisignerA, frag1)
		frag2 := newSponsoredBatch()
		signSponsorBatchFragment(multisignerB, frag2)

		blob, err := CombineBatchSigners([]transaction.Batch{*frag1, *frag2})
		require.NoError(t, err)

		decodedBatch, batchSigners := decodeCombinedBatch(t, blob)
		require.Len(t, batchSigners, 1)
		require.Equal(t, sponsorAccount, batchSigners[0].BatchSigner.Account)
		assertValidNestedBatchSigners(t, decodedBatch, batchSigners[0], 2)
	})
}
