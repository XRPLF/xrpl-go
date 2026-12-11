package wallet

import (
	"encoding/hex"
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	wallettypes "github.com/XRPLF/xrpl-go/xrpl/wallet/types"
)

// SignMultiBatchOptions is a set of options for signing a multi-account Batch transaction.
// BatchAccount is the account that will be used to sign the batch transaction.
// Multisign is a boolean that indicates if the wallet should be used as a multisign account.
// MultisignAccount is the account that will be used to sign the batch transaction.
type SignMultiBatchOptions struct {
	BatchAccount     *wallettypes.BatchAccount
	Multisign        bool
	MultisignAccount string
}

// SignMultiBatch signs a multi-account Batch transaction.
// It takes a wallet, a batch transaction, and a set of options.
// It returns an error if the transaction is invalid.
func SignMultiBatch(wallet Wallet, tx *transaction.FlatTransaction, opts *SignMultiBatchOptions) error {
	batchAccount := wallet.ClassicAddress.String()
	var multisignAddress string

	if opts != nil {
		if opts.BatchAccount != nil {
			batchAccount = opts.BatchAccount.String()
		}

		if opts.MultisignAccount != "" {
			multisignAddress = opts.MultisignAccount
		} else if opts.Multisign {
			multisignAddress = wallet.ClassicAddress.String()
		}
	}

	// A BatchV1_1 signer must authorize an inner transaction as its Account or
	// Delegate, or be the Counterparty of an inner transaction.
	batchAccountExists := false
	rawTxs, ok := (*tx)["RawTransactions"].([]map[string]any)
	if !ok {
		return wallettypes.ErrRawTransactionsFieldIsNotAnArray
	}
	for _, rawTx := range rawTxs {
		innerRawTx, ok := rawTx["RawTransaction"].(map[string]any)
		if !ok {
			return wallettypes.ErrRawTransactionFieldIsNotAnObject
		}

		authorizer, ok := typecheck.ToString(innerRawTx["Account"])
		if !ok {
			return ErrBatchAccountNotFound
		}
		if delegate, ok := typecheck.ToString(innerRawTx["Delegate"]); ok {
			authorizer = delegate
		}
		counterparty := ""
		if value, ok := typecheck.ToString(innerRawTx["Counterparty"]); ok {
			counterparty = value
		}
		if authorizer == batchAccount || counterparty == batchAccount {
			batchAccountExists = true
			break
		}
	}

	if !batchAccountExists {
		return ErrBatchAccountNotFound
	}

	payload, err := wallettypes.FromFlatBatchTransaction(tx)
	if err != nil {
		return err
	}
	payload.BatchAccount = batchAccount
	payload.SignerAccount = multisignAddress

	encodedBatch, err := binarycodec.EncodeForSigningBatch(payload.Flatten())
	if err != nil {
		return err
	}

	hexBatch, err := hex.DecodeString(encodedBatch)
	if err != nil {
		return err
	}

	signature, err := keypairs.Sign(string(hexBatch), wallet.PrivateKey)
	if err != nil {
		return err
	}

	var batchSigner types.BatchSigner

	if multisignAddress != "" {
		batchSigner = types.BatchSigner{
			BatchSigner: types.BatchSignerData{
				Account: types.Address(batchAccount),
				Signers: []types.Signer{
					{
						SignerData: types.SignerData{
							Account:       types.Address(multisignAddress),
							SigningPubKey: wallet.PublicKey,
							TxnSignature:  signature,
						},
					},
				},
			},
		}
	} else {
		batchSigner = types.BatchSigner{
			BatchSigner: types.BatchSignerData{
				Account:       types.Address(batchAccount),
				SigningPubKey: wallet.PublicKey,
				TxnSignature:  signature,
			},
		}
	}

	(*tx)["BatchSigners"] = []map[string]any{batchSigner.Flatten()}

	return nil
}

func batchSignerMode(d types.BatchSignerData) (multisigned bool, err error) {
	hasSingle := d.SigningPubKey != "" || d.TxnSignature != ""
	switch {
	case len(d.Signers) > 0 && hasSingle:
		return false, ErrIncompatibleBatchSigners
	case len(d.Signers) > 0:
		return true, nil
	case d.SigningPubKey != "" && d.TxnSignature != "":
		return false, nil
	default:
		return false, xrpl.ErrInvalidSigner
	}
}

type batchSignerGroup struct {
	account       types.Address
	multisigned   bool
	signingPubKey string
	txnSignature  string
	nested        signerSet
}

func (g *batchSignerGroup) toBatchSigner() types.BatchSigner {
	if g.multisigned {
		return types.BatchSigner{
			BatchSigner: types.BatchSignerData{
				Account: g.account,
				Signers: g.nested.sorted(),
			},
		}
	}
	return types.BatchSigner{
		BatchSigner: types.BatchSignerData{
			Account:       g.account,
			SigningPubKey: g.signingPubKey,
			TxnSignature:  g.txnSignature,
		},
	}
}

func validateBatchFragment(tx *transaction.Batch) (*wallettypes.BatchSignable, error) {
	if len(tx.BatchSigners) == 0 {
		return nil, ErrTxMustIncludeBatchSigner
	}
	if tx.TxnSignature != "" || len(tx.Signers) > 0 {
		return nil, ErrTransactionAlreadySigned
	}
	return wallettypes.FromBatchTransaction(tx)
}

func mergeBatchSigner(grouped map[accountID]*batchSignerGroup, signer types.BatchSigner, outerAccountID accountID) error {
	decodedSigner, err := decodeSignerAddress(signer.BatchSigner.Account.String())
	if err != nil {
		return fmt.Errorf("batch signer account: %w", err)
	}
	if decodedSigner.AccountID == outerAccountID {
		return nil
	}

	multisigned, err := batchSignerMode(signer.BatchSigner)
	if err != nil {
		return fmt.Errorf("batch signer %s: %w", decodedSigner.Classic, err)
	}

	group, exists := grouped[decodedSigner.AccountID]
	if !exists {
		group = &batchSignerGroup{
			account:       types.Address(decodedSigner.Classic),
			multisigned:   multisigned,
			signingPubKey: signer.BatchSigner.SigningPubKey,
			txnSignature:  signer.BatchSigner.TxnSignature,
		}
		grouped[decodedSigner.AccountID] = group
	} else if group.multisigned != multisigned {
		return fmt.Errorf("batch signer %s: %w", decodedSigner.Classic, ErrIncompatibleBatchSigners)
	}

	if !multisigned {
		return nil
	}

	for _, inner := range signer.BatchSigner.Signers {
		if err := group.nested.add(inner); err != nil {
			return fmt.Errorf("batch signer nested signer: %w", err)
		}
	}
	return nil
}

// CombineBatchSigners combines BatchSigners across unsigned Batch fragments into a single encoded
// transaction blob. It excludes the outer submitter, normalizes batch and nested signer accounts to
// canonical classic addresses, merges distinct nested Signers for multisigned fragments of the same
// account (first-input-wins on duplicates), orders outer and nested signers by AccountID bytes, and
// returns ErrIncompatibleBatchSigners if single-signed and multisigned entries are combined for the
// same account.
func CombineBatchSigners(transactions []transaction.Batch) (string, error) {
	if len(transactions) == 0 {
		return "", ErrNoTransactionsProvided
	}

	prevBatchSignable, err := validateBatchFragment(&transactions[0])
	if err != nil {
		return "", err
	}
	decodedOuter, err := addresscodec.DecodeAddress(transactions[0].Account.String())
	if err != nil {
		return "", fmt.Errorf("outer account: %w", err)
	}

	grouped := make(map[accountID]*batchSignerGroup)
	for i := range transactions {
		if i > 0 {
			batchSignable, err := validateBatchFragment(&transactions[i])
			if err != nil {
				return "", err
			}
			if !prevBatchSignable.Equals(batchSignable) {
				return "", ErrBatchSignableNotEqual
			}
		}

		for _, signer := range transactions[i].BatchSigners {
			if err := mergeBatchSigner(grouped, signer, decodedOuter.AccountID); err != nil {
				return "", err
			}
		}
	}

	ids := sortedAccountIDs(grouped)
	uniqueSigners := make([]types.BatchSigner, len(ids))
	for i, id := range ids {
		uniqueSigners[i] = grouped[id].toBatchSigner()
	}

	tx := transactions[0]
	tx.BatchSigners = uniqueSigners

	return binarycodec.Encode(tx.Flatten())
}
