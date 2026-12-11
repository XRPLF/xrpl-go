package wallet

import (
	"encoding/hex"
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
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
	if tx == nil || *tx == nil {
		return ErrNilTransaction
	}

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

	decodedBatchAccount, err := sponsorSignerAddress(batchAccount)
	if err != nil {
		return fmt.Errorf("batch account: %w", err)
	}
	batchAccount = decodedBatchAccount.Classic

	if multisignAddress != "" {
		decodedMultisign, multisignErr := sponsorSignerAddress(multisignAddress)
		if multisignErr != nil {
			return fmt.Errorf("multisign account: %w", multisignErr)
		}
		multisignAddress = decodedMultisign.Classic
	}

	// A BatchV1_1 signer must authorize an inner transaction as its Account or
	// Delegate, be the Counterparty of an inner transaction, or be the Sponsor
	// of a co-signed inner transaction (carrying a SponsorSignature placeholder)
	// that differs from the outer Batch Account. A pre-funded sponsorship has no
	// SponsorSignature and needs no BatchSigners entry; the outer account signs
	// the Batch itself and is rejected by rippled with temBAD_SIGNER if included
	// in BatchSigners.
	outerAccount, ok := typecheck.ToString((*tx)["Account"])
	if !ok || outerAccount == "" {
		return wallettypes.ErrAccountFieldIsNotAString
	}
	decodedOuterAccount, err := addresscodec.DecodeAddress(outerAccount)
	if err != nil {
		return fmt.Errorf("outer account: %w", err)
	}

	batchAccountExists := false
	rawTxs, ok := (*tx)["RawTransactions"].([]map[string]any)
	if !ok {
		return wallettypes.ErrRawTransactionsFieldIsNotAnArray
	}
	for i, rawTx := range rawTxs {
		innerRawTx, innerOK := rawTx["RawTransaction"].(map[string]any)
		if !innerOK {
			return fmt.Errorf("raw transaction %d: %w", i, wallettypes.ErrRawTransactionFieldIsNotAnObject)
		}

		flags, flagsOK := typecheck.ToUint32(innerRawTx["Flags"])
		if !flagsOK || !flag.Contains(flags, types.TfInnerBatchTxn) {
			return fmt.Errorf("raw transaction %d: %w", i, types.ErrBatchMissingInnerFlag)
		}

		sponsorSig, sponsorErr := transaction.InspectSponsorFields(innerRawTx)
		if sponsorErr != nil {
			return fmt.Errorf("raw transaction %d: %w", i, sponsorErr)
		}

		authorizer, authorizerOK := typecheck.ToString(innerRawTx["Account"])
		if !authorizerOK {
			return fmt.Errorf("raw transaction %d: %w", i, ErrBatchAccountNotFound)
		}
		if delegate, delegateOK := typecheck.ToString(innerRawTx["Delegate"]); delegateOK {
			authorizer = delegate
		}
		decodedAuthorizer, authorizerErr := addresscodec.DecodeAddress(authorizer)
		if authorizerErr != nil {
			return fmt.Errorf("raw transaction %d: %w", i, authorizerErr)
		}
		if decodedAuthorizer.AccountID == decodedBatchAccount.AccountID {
			batchAccountExists = true
			continue
		}

		if counterparty, counterpartyOK := typecheck.ToString(innerRawTx["Counterparty"]); counterpartyOK && counterparty != "" {
			decodedCounterparty, counterpartyErr := addresscodec.DecodeAddress(counterparty)
			if counterpartyErr != nil {
				return fmt.Errorf("raw transaction %d: %w", i, counterpartyErr)
			}
			if decodedCounterparty.AccountID == decodedBatchAccount.AccountID {
				batchAccountExists = true
				continue
			}
		}

		if sponsorSig != nil {
			sponsor, _ := typecheck.ToString(innerRawTx["Sponsor"])
			decodedSponsor, sponsorDecodeErr := addresscodec.DecodeAddress(sponsor)
			if sponsorDecodeErr != nil {
				return fmt.Errorf("raw transaction %d: %w", i, sponsorDecodeErr)
			}
			if decodedSponsor.AccountID != decodedOuterAccount.AccountID &&
				decodedSponsor.AccountID == decodedBatchAccount.AccountID {
				batchAccountExists = true
			}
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

// CombineBatchSigners combines the batch signers of a set of transactions into a single transaction.
// It takes a slice of transactions and returns a single transaction with the combined batch signers.
// It returns an error if the transactions are invalid.
func CombineBatchSigners(transactions []transaction.Batch) (string, error) {
	if len(transactions) == 0 {
		return "", ErrNoTransactionsProvided
	}

	var prevBatchSignable *wallettypes.BatchSignable

	signers := []types.BatchSigner{}

	for index, tx := range transactions {
		if len(tx.BatchSigners) == 0 {
			return "", ErrTxMustIncludeBatchSigner
		}

		if tx.TxnSignature != "" || len(tx.Signers) > 0 {
			return "", ErrTransactionAlreadySigned
		}

		batchSignable, err := wallettypes.FromBatchTransaction(&tx)
		if err != nil {
			return "", err
		}

		if index == 0 {
			prevBatchSignable = batchSignable
		} else if !prevBatchSignable.Equals(batchSignable) {
			return "", ErrBatchSignableNotEqual
		}

		// Add signers from this transaction, excluding the batch submitter
		for _, signer := range tx.BatchSigners {
			if signer.BatchSigner.Account != transactions[0].Account {
				signers = append(signers, signer)
			}
		}
	}

	if err := xrpl.SortByAccountID(signers, func(signer types.BatchSigner) (string, error) {
		return signer.BatchSigner.Account.String(), nil
	}); err != nil {
		return "", err
	}

	uniqueSigners := make([]types.BatchSigner, 0, len(signers))
	var previousAccount types.Address
	for _, signer := range signers {
		if signer.BatchSigner.Account == previousAccount {
			continue
		}
		uniqueSigners = append(uniqueSigners, signer)
		previousAccount = signer.BatchSigner.Account
	}

	tx := transactions[0]
	tx.BatchSigners = uniqueSigners

	return binarycodec.Encode(tx.Flatten())
}
