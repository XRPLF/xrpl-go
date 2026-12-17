package wallet

import (
	"errors"
	"fmt"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/bsv-blockchain/go-sdk/compat/bip39"
)

var (
	// mnemonic

	// ErrNonCanonicalMnemonic is returned when normalized mnemonic words are not separated by single ASCII spaces.
	ErrNonCanonicalMnemonic = fmt.Errorf("%w: normalized mnemonic must use single ASCII spaces without leading or trailing whitespace", bip39.ErrInvalidMnemonic)
	// ErrInvalidDerivationPath is returned when a BIP32 derivation path is malformed or contains out-of-range indices.
	ErrInvalidDerivationPath = errors.New("invalid BIP32 derivation path")

	// secret numbers

	// ErrInvalidSecretNumbers is returned when XLS-12 secret numbers are malformed or out of range.
	ErrInvalidSecretNumbers = errors.New("invalid secret numbers")
	// ErrInvalidSecretNumbersChecksum is returned when an XLS-12 secret number block fails its checksum.
	ErrInvalidSecretNumbersChecksum = fmt.Errorf("%w: checksum mismatch", ErrInvalidSecretNumbers)

	// signing

	// ErrSignerAccountMismatch is returned when the wallet does not match the required single signer.
	ErrSignerAccountMismatch = errors.New("wallet must match Delegate if present, otherwise Account")
	// ErrNilTransaction is returned when a nil transaction map is provided.
	ErrNilTransaction = errors.New("transaction cannot be nil")
	// ErrAmountAndDeliverMaxMustBeIdentical is returned when signing a Payment with conflicting Amount and DeliverMax fields.
	ErrAmountAndDeliverMaxMustBeIdentical = clientinternal.ErrAmountAndDeliverMaxMustBeIdentical
	// ErrInvalidSignedTransaction is returned when signing fields are invalid or an inner Batch transaction is signed standalone.
	ErrInvalidSignedTransaction = clientinternal.ErrInvalidSignedTransaction

	// verification

	// ErrEmptyTransactionBlob is returned when verifying an empty transaction blob.
	ErrEmptyTransactionBlob = errors.New("transaction blob cannot be empty")
	// ErrMissingTxnSignature is returned when verifying a transaction that has no TxnSignature.
	ErrMissingTxnSignature = errors.New("transaction is missing a signature, TxnSignature")
	// ErrMissingSigningPubKey is returned when verifying a transaction without a SigningPubKey.
	ErrMissingSigningPubKey = errors.New("transaction is missing a public key, SigningPubKey")

	// address

	// ErrAddressHasTag is returned when an X-address carries an embedded tag (zero or non-zero).
	ErrAddressHasTag = errors.New("x-address must not carry a tag")
	// ErrInvalidMasterAddress is returned when a masterAddress override is not a valid classic or untagged X-address.
	ErrInvalidMasterAddress = errors.New("invalid master address")
	// ErrMasterAddressZero is returned when a masterAddress decodes to ACCOUNT_ZERO.
	// It wraps both ErrInvalidMasterAddress and transaction.ErrZeroAccountID so callers can match either.
	ErrMasterAddressZero = fmt.Errorf("%w: %w", ErrInvalidMasterAddress, transaction.ErrZeroAccountID)

	// batch

	// ErrBatchAccountNotFound is returned when the batch account is not found in the transaction.
	ErrBatchAccountNotFound = errors.New("batch account not found in transaction")
	// ErrBatchOuterAccountSigner is returned when the outer Batch Account tries to sign as a BatchSigner.
	ErrBatchOuterAccountSigner = fmt.Errorf("%w: outer Batch account signs the Batch itself", ErrBatchAccountNotFound)
	// ErrBatchMultisignSelf is returned when a multisigned BatchSigner uses the batch account itself as a signer.
	ErrBatchMultisignSelf = errors.New("multisign account cannot match batch account")
	// ErrTransactionMustBeBatch is returned when the transaction is not a batch transaction.
	ErrTransactionMustBeBatch = errors.New("transaction must be a batch transaction")
	// ErrNoTransactionsProvided is returned when no transactions are provided.
	ErrNoTransactionsProvided = errors.New("no transactions provided")
	// ErrTxMustIncludeBatchSigner is returned when the transaction does not include a batch signer.
	ErrTxMustIncludeBatchSigner = errors.New("transaction must include a batch signer")
	// ErrTransactionAlreadySigned is returned when the transaction has already been signed.
	ErrTransactionAlreadySigned = errors.New("transaction has already been signed")
	// ErrBatchSignableNotEqual is returned when the batch signable is not equal.
	ErrBatchSignableNotEqual = errors.New("batch signable is not equal")
	// ErrIncompatibleBatchSigners is returned when single-signed and multisigned BatchSigners are combined for the same account.
	ErrIncompatibleBatchSigners = errors.New("cannot combine single-signed and multisigned batch signers for the same account")
	// ErrInvalidBatchSignature is returned when a BatchSigner signature does not verify against the Batch signing payload.
	ErrInvalidBatchSignature = errors.New("invalid batch signature")

	// sponsor

	// ErrSponsorAlreadySigned is returned when SponsorSignature is already present.
	ErrSponsorAlreadySigned = errors.New("transaction already has SponsorSignature")
	// ErrAccountMustSignFirst is returned when sponsor signing lacks account signatures.
	ErrAccountMustSignFirst = errors.New("account must sign before the sponsor")
	// ErrSponsorWalletMismatch is returned when a single-signing wallet does not match Sponsor.
	ErrSponsorWalletMismatch = errors.New("sponsor does not match the signing wallet")
	// ErrTxMustIncludeSponsorSigners is returned when a fragment has no sponsor multisigners.
	ErrTxMustIncludeSponsorSigners = errors.New("transaction must include SponsorSignature.Signers")
	// ErrSponsorTxNotEqual is returned when sponsor fragments differ on the wire.
	ErrSponsorTxNotEqual = errors.New("transactions are not equivalent (excluding SponsorSignature.Signers)")

	// counterparty

	// ErrTxMustBeLoanSet is returned when the transaction is not a LoanSet.
	ErrTxMustBeLoanSet = errors.New("transaction must be a LoanSet")
	// ErrCounterpartyAlreadySigned is returned when CounterpartySignature is already set.
	ErrCounterpartyAlreadySigned = errors.New("counterparty has already signed this transaction")
	// ErrBrokerMustSignFirst is returned when the first party has not yet signed.
	ErrBrokerMustSignFirst = errors.New("transaction must be signed by the first party before the counterparty can sign")
	// ErrNoTransactionsToSign is returned when a counterparty or sponsor combiner receives an empty slice.
	ErrNoTransactionsToSign = errors.New("no transactions provided to combine")
	// ErrTxMustIncludeCounterpartySigners is returned when CounterpartySignature.Signers is missing or empty.
	ErrTxMustIncludeCounterpartySigners = errors.New("transaction must include counterparty signers in CounterpartySignature.Signers")
	// ErrLoanSetTxNotEqual is returned when blobs do not represent equivalent transactions.
	ErrLoanSetTxNotEqual = errors.New("transactions are not equivalent (excluding CounterpartySignature.Signers)")

	// payment channel

	// ErrInvalidPaymentChannelClaimAmount is returned when a payment channel claim amount is not a whole number of drops in [0, currency.MaxNativeDrops].
	ErrInvalidPaymentChannelClaimAmount = errors.New("payment channel claim amount must be a whole number of drops between 0 and 100000000000000000")
	// ErrInvalidPaymentChannelClaimSignature is returned when a payment channel claim signature is not a non-empty hexadecimal byte string.
	ErrInvalidPaymentChannelClaimSignature = errors.New("payment channel claim signature must be a non-empty hex string")
)
