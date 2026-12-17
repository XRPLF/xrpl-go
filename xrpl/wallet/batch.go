package wallet

import (
	"encoding/hex"
	"errors"
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
	wallettypes "github.com/XRPLF/xrpl-go/xrpl/wallet/types"
)

// SignMultiBatchOptions selects the account and signing mode for one Batch authorization.
type SignMultiBatchOptions struct {
	// BatchAccount identifies the required authorizer. It defaults to the wallet address.
	BatchAccount *wallettypes.BatchAccount
	// Multisign signs for BatchAccount as a member of its signer list.
	Multisign bool
	// MultisignAccount overrides the signer address and enables multisigning.
	// Use it when the wallet holds a regular key for a signer.
	MultisignAccount string
}

// SignMultiBatch signs a multi-account Batch transaction for a required BatchV1_1
// signer: an inner transaction's authorizer (Delegate when present, else Account),
// Counterparty, or co-signed Sponsor (carrying a SponsorSignature placeholder).
// The outer Batch Account signs the Batch transaction itself and is rejected with
// ErrBatchOuterAccountSigner. Multisigned BatchSigners cannot use the batch
// account itself as a signer (ErrBatchMultisignSelf).
//
// On success, SignMultiBatch replaces BatchSigners in the caller's map with
// one entry. Sign separate copies and use [CombineBatchSigners] to merge them.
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

	decodedBatchAccount, err := decodeSignerAddress(batchAccount)
	if err != nil {
		return fmt.Errorf("batch account: %w", err)
	}
	batchAccount = decodedBatchAccount.Classic

	if multisignAddress != "" {
		decodedMultisign, multisignErr := decodeSignerAddress(multisignAddress)
		if multisignErr != nil {
			return fmt.Errorf("multisign account: %w", multisignErr)
		}
		if decodedMultisign.AccountID == decodedBatchAccount.AccountID {
			return fmt.Errorf("multisign account: %w", ErrBatchMultisignSelf)
		}
		multisignAddress = decodedMultisign.Classic
	}

	// A BatchV1_1 signer must be in rippled's requiredSigners set: each inner
	// transaction's authorizer (Delegate when present, else Account),
	// Counterparty, or co-signed Sponsor (carrying a SponsorSignature
	// placeholder), excluding the outer Batch Account in every role. The outer
	// account signs the Batch itself and is rejected by rippled with
	// temBAD_SIGNER if included in BatchSigners.
	required, decodedOuterAccount, err := batchRequiredSigners(*tx)
	if err != nil {
		return err
	}
	if decodedBatchAccount.AccountID == decodedOuterAccount.AccountID {
		return ErrBatchOuterAccountSigner
	}
	if _, ok := required[decodedBatchAccount.AccountID]; !ok {
		return ErrBatchAccountNotFound
	}

	payload, err := wallettypes.FromFlatBatchTransaction(tx)
	if err != nil {
		return err
	}
	payload.Account = decodedOuterAccount.Classic

	message, err := encodeBatchSigningMessage(payload, batchAccount, multisignAddress)
	if err != nil {
		return err
	}

	signature, err := keypairs.Sign(message, wallet.PrivateKey)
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

func encodeBatchSigningMessage(base *wallettypes.BatchSignable, batchAccount, signerAccount string) (string, error) {
	payload := *base
	payload.BatchAccount = batchAccount
	payload.SignerAccount = signerAccount

	encodedBatch, err := binarycodec.EncodeForSigningBatch(payload.Flatten())
	if err != nil {
		return "", err
	}
	hexBatch, err := hex.DecodeString(encodedBatch)
	if err != nil {
		return "", err
	}
	return string(hexBatch), nil
}

func verifyBatchSignature(base *wallettypes.BatchSignable, batchAccount, signerAccount, publicKey, signature string) error {
	message, err := encodeBatchSigningMessage(base, batchAccount, signerAccount)
	if err != nil {
		return err
	}
	valid, err := keypairs.Validate(message, publicKey, signature)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidBatchSignature, err)
	}
	if !valid {
		return ErrInvalidBatchSignature
	}
	return nil
}

func batchSignerMode(d *types.BatchSignerData) (multisigned bool, err error) {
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

func validateBatchFragment(tx *transaction.Batch, snapshotInners bool) (*wallettypes.BatchSignable, []transaction.RawTransaction, error) {
	if len(tx.BatchSigners) == 0 {
		return nil, nil, ErrTxMustIncludeBatchSigner
	}
	if tx.TxnSignature != "" || len(tx.Signers) > 0 {
		return nil, nil, ErrTransactionAlreadySigned
	}
	if !snapshotInners {
		signable, err := wallettypes.FromBatchTransaction(tx)
		return signable, nil, err
	}

	// Validate outer BatchSignable fields before calling Inner so error
	// precedence matches FromBatchTransaction.
	if _, err := wallettypes.FromBatchTransaction(&transaction.Batch{BaseTx: tx.BaseTx}); err != nil {
		return nil, nil, err
	}

	var inners []transaction.RawTransaction
	if len(tx.RawTransactions) > 0 {
		inners = make([]transaction.RawTransaction, len(tx.RawTransactions))
		for i := range tx.RawTransactions {
			inner, err := tx.RawTransactions[i].Inner()
			if err != nil {
				return nil, nil, fmt.Errorf("%w: %w", wallettypes.ErrRawTransactionFieldIsNotAnObject, err)
			}
			inners[i] = transaction.RawTransaction{RawTransaction: inner}
		}
	}

	snapshotted := *tx
	snapshotted.RawTransactions = inners
	signable, err := wallettypes.FromBatchTransaction(&snapshotted)
	if err != nil {
		return nil, nil, err
	}
	return signable, inners, nil
}

func mergeBatchSigner(
	grouped map[accountID]*batchSignerGroup,
	batchSignable *wallettypes.BatchSignable,
	signer *types.BatchSigner,
	outerAccountID accountID,
) error {
	decodedSigner, err := decodeSignerAddress(signer.BatchSigner.Account.String())
	if err != nil {
		return fmt.Errorf("batch signer account: %w", err)
	}
	if decodedSigner.AccountID == outerAccountID {
		return nil
	}

	multisigned, err := batchSignerMode(&signer.BatchSigner)
	if err != nil {
		return fmt.Errorf("batch signer %s: %w", decodedSigner.Classic, err)
	}

	group, exists := grouped[decodedSigner.AccountID]
	if exists && group.multisigned != multisigned {
		return fmt.Errorf("batch signer %s: %w", decodedSigner.Classic, ErrIncompatibleBatchSigners)
	}

	if !multisigned {
		if err := verifyBatchSignature(
			batchSignable,
			decodedSigner.Classic,
			"",
			signer.BatchSigner.SigningPubKey,
			signer.BatchSigner.TxnSignature,
		); err != nil {
			return fmt.Errorf("batch signer %s: %w", decodedSigner.Classic, err)
		}
		if !exists {
			grouped[decodedSigner.AccountID] = &batchSignerGroup{
				account:       types.Address(decodedSigner.Classic),
				signingPubKey: signer.BatchSigner.SigningPubKey,
				txnSignature:  signer.BatchSigner.TxnSignature,
			}
		}
		return nil
	}

	if !exists {
		group = &batchSignerGroup{
			account:     types.Address(decodedSigner.Classic),
			multisigned: true,
		}
		grouped[decodedSigner.AccountID] = group
	}

	for j := range signer.BatchSigner.Signers {
		inner := &signer.BatchSigner.Signers[j]
		decodedInner, err := decodeValidSigner(inner)
		if err != nil {
			return fmt.Errorf("batch signer %s nested signer: %w", decodedSigner.Classic, err)
		}
		if decodedInner.AccountID == decodedSigner.AccountID {
			return fmt.Errorf("batch signer %s nested signer %s: %w", decodedSigner.Classic, decodedInner.Classic, ErrBatchMultisignSelf)
		}
		if err := verifyBatchSignature(
			batchSignable,
			decodedSigner.Classic,
			decodedInner.Classic,
			inner.SignerData.SigningPubKey,
			inner.SignerData.TxnSignature,
		); err != nil {
			return fmt.Errorf("batch signer %s nested signer %s: %w", decodedSigner.Classic, decodedInner.Classic, err)
		}
		group.nested.insert(decodedInner, inner)
	}
	return nil
}

// CombineBatchSigners combines BatchSigners across unsigned Batch fragments into a single encoded
// transaction blob. It excludes the outer submitter, normalizes batch and nested signer accounts to
// canonical classic addresses, verifies every non-submitter signature against the Batch signing
// payload (returning ErrInvalidBatchSignature on mismatch), rejects self-multisigned nested Signers
// with ErrBatchMultisignSelf, merges distinct nested Signers for multisigned fragments of the same
// account (first-input-wins on duplicates), orders outer and nested signers by AccountID bytes, and
// returns ErrIncompatibleBatchSigners if single-signed and multisigned entries are combined for the
// same account. It verifies supplied public keys against the signing payload; it does not verify
// ledger authorization or signer quorum.
func CombineBatchSigners(transactions []transaction.Batch) (string, error) {
	if len(transactions) == 0 {
		return "", ErrNoTransactionsProvided
	}

	var prevBatchSignable *wallettypes.BatchSignable
	var firstInners []transaction.RawTransaction
	var outerAccountID accountID
	var outerClassic string

	grouped := make(map[accountID]*batchSignerGroup, len(transactions))
	for i := range transactions {
		fragment := &transactions[i]
		batchSignable, inners, err := validateBatchFragment(fragment, i == 0)
		if err != nil {
			return "", fmt.Errorf("batch fragment %d: %w", i, err)
		}

		decodedOuter, err := batchOuterAccount(fragment.Account.String())
		if err != nil {
			return "", fmt.Errorf("batch fragment %d: %w", i, err)
		}
		batchSignable.Account = decodedOuter.Classic

		if i == 0 {
			outerAccountID = decodedOuter.AccountID
			outerClassic = decodedOuter.Classic
			prevBatchSignable = batchSignable
			firstInners = inners
		} else if !prevBatchSignable.Equals(batchSignable) {
			return "", fmt.Errorf("batch fragment %d: %w", i, ErrBatchSignableNotEqual)
		}

		for j := range fragment.BatchSigners {
			if err := mergeBatchSigner(grouped, batchSignable, &fragment.BatchSigners[j], outerAccountID); err != nil {
				return "", fmt.Errorf("batch fragment %d: %w", i, err)
			}
		}
	}

	ids := sortedAccountIDs(grouped)
	var uniqueSigners []types.BatchSigner
	if len(ids) > 0 {
		uniqueSigners = make([]types.BatchSigner, len(ids))
		for i, id := range ids {
			uniqueSigners[i] = grouped[id].toBatchSigner()
		}
	}

	tx := transactions[0]
	tx.Account = types.Address(outerClassic)
	tx.RawTransactions = firstInners
	tx.BatchSigners = uniqueSigners

	return binarycodec.Encode(tx.Flatten())
}

func batchOuterAccount(address string) (addresscodec.DecodedAddress, error) {
	decoded, err := decodeUntaggedAccount(address, nil, transaction.ErrAccountZero)
	if err != nil {
		return addresscodec.DecodedAddress{}, fmt.Errorf("outer account: %w", err)
	}
	return decoded, nil
}

// batchRequiredSigners validates each inner Batch transaction's flag and
// sponsor fields and returns rippled's requiredSigners set with the outer Batch
// Account excluded from every role, along with the decoded outer Account.
func batchRequiredSigners(tx transaction.FlatTransaction) (map[[addresscodec.AccountAddressLength]byte]struct{}, addresscodec.DecodedAddress, error) {
	outerAccount, ok := typecheck.ToString(tx["Account"])
	if !ok || outerAccount == "" {
		return nil, addresscodec.DecodedAddress{}, wallettypes.ErrAccountFieldIsNotAString
	}
	decodedOuterAccount, err := batchOuterAccount(outerAccount)
	if err != nil {
		return nil, addresscodec.DecodedAddress{}, err
	}

	rawTxs, ok := tx["RawTransactions"].([]map[string]any)
	if !ok {
		return nil, addresscodec.DecodedAddress{}, wallettypes.ErrRawTransactionsFieldIsNotAnArray
	}

	required := make(map[[addresscodec.AccountAddressLength]byte]struct{}, len(rawTxs))
	addRequired := func(index int, address string) error {
		decoded, decodeErr := addresscodec.DecodeAddress(address)
		if decodeErr != nil {
			return fmt.Errorf("raw transaction %d: %w", index, decodeErr)
		}
		if decoded.AccountID != decodedOuterAccount.AccountID {
			required[decoded.AccountID] = struct{}{}
		}
		return nil
	}

	for i, rawTx := range rawTxs {
		innerRawTx, innerOK := rawTx["RawTransaction"].(map[string]any)
		if !innerOK {
			return nil, addresscodec.DecodedAddress{}, fmt.Errorf("raw transaction %d: %w", i, wallettypes.ErrRawTransactionFieldIsNotAnObject)
		}

		flags, flagsOK := typecheck.ToUint32(innerRawTx["Flags"])
		if !flagsOK || !flag.Contains(flags, types.TfInnerBatchTxn) {
			return nil, addresscodec.DecodedAddress{}, fmt.Errorf("raw transaction %d: %w", i, types.ErrBatchMissingInnerFlag)
		}

		sponsorSig, sponsorErr := transaction.InspectSponsorFields(innerRawTx)
		if sponsorErr != nil {
			return nil, addresscodec.DecodedAddress{}, fmt.Errorf("raw transaction %d: %w", i, sponsorErr)
		}

		_, authorizer, initiatorErr := clientinternal.Initiator(innerRawTx)
		if errors.Is(initiatorErr, transaction.ErrInvalidAccount) {
			initiatorErr = ErrBatchAccountNotFound
		}
		if initiatorErr != nil {
			return nil, addresscodec.DecodedAddress{}, fmt.Errorf("raw transaction %d: %w", i, initiatorErr)
		}
		if addErr := addRequired(i, authorizer); addErr != nil {
			return nil, addresscodec.DecodedAddress{}, addErr
		}

		if counterparty, counterpartyOK := typecheck.ToString(innerRawTx["Counterparty"]); counterpartyOK && counterparty != "" {
			if addErr := addRequired(i, counterparty); addErr != nil {
				return nil, addresscodec.DecodedAddress{}, addErr
			}
		}

		if sponsorSig != nil {
			sponsor, _ := typecheck.ToString(innerRawTx["Sponsor"])
			if addErr := addRequired(i, sponsor); addErr != nil {
				return nil, addresscodec.DecodedAddress{}, addErr
			}
		}
	}

	return required, decodedOuterAccount, nil
}
