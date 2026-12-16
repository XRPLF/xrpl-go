package transaction

import (
	"errors"
	"fmt"

	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

var (
	errTooManyTransactionSigners  = errors.New("signers: at most 32 transaction signers are allowed")
	errDuplicateTransactionSigner = errors.New("signers: duplicate account")
	errUnsortedTransactionSigners = errors.New("signers: accounts must be sorted ascending by AccountID")

	// ErrDestinationAccountConflict is returned when the Destination matches the Account.
	ErrDestinationAccountConflict = errors.New("destination cannot be the same as the Account")
	// ErrTransactionTypeMissing is returned when the TransactionType field is absent
	// or not a recognized transaction type name or numeric code in definitions.json.
	ErrTransactionTypeMissing = errors.New("transaction type is missing or not a recognized transaction type name or code")
	// ErrInvalidFlagsValue is returned when the Flags field is present but cannot
	// be coerced to a uint32.
	ErrInvalidFlagsValue = errors.New("invalid Flags: must be a non-negative integer that fits in uint32 ([0, 4294967295])")
	// ErrInvalidAccount is returned when the Account field does not meet XRPL address standards.
	ErrInvalidAccount = errors.New("invalid xrpl address for Account")
	// ErrZeroAccountID is wrapped by the field-specific error when an address decodes to
	// ACCOUNT_ZERO. The address is well-formed in either form, but no keypair can produce
	// it, so the account it names can never sign. It aliases types.ErrZeroAccountID so
	// transaction and transaction/types validators report one error identity for this condition.
	ErrZeroAccountID = types.ErrZeroAccountID
	// ErrAccountZero is returned when Account decodes to ACCOUNT_ZERO. It wraps both
	// ErrInvalidAccount and ErrZeroAccountID so a caller can match the field or the condition.
	ErrAccountZero = fmt.Errorf("%w: %w", ErrInvalidAccount, ErrZeroAccountID)
	// ErrInvalidDelegate is returned when the Delegate field does not meet XRPL address standards.
	ErrInvalidDelegate = errors.New("invalid xrpl address for Delegate")
	// ErrDelegateZero is returned when Delegate decodes to ACCOUNT_ZERO. It wraps both
	// ErrInvalidDelegate and ErrZeroAccountID so a caller can match the field or the condition.
	ErrDelegateZero = fmt.Errorf("%w: %w", ErrInvalidDelegate, ErrZeroAccountID)
	// ErrDelegateTagNotAllowed is returned when Delegate is an X-address with an embedded
	// tag. Delegate has no companion tag field to carry it. It wraps ErrInvalidDelegate and
	// ErrAccountIDTagNotAllowed so a caller can match the field or the condition.
	ErrDelegateTagNotAllowed = fmt.Errorf("%w: %w", ErrInvalidDelegate, ErrAccountIDTagNotAllowed)
	// ErrDelegateAccountConflict is returned when the Delegate matches the Account.
	ErrDelegateAccountConflict = errors.New("addresses for Account and Delegate cannot be the same")
	// ErrPseudoTransactionSponsorship is returned when client validation rejects
	// sponsorship fields on a consensus-generated pseudo-transaction.
	ErrPseudoTransactionSponsorship = errors.New("pseudo-transactions cannot be sponsored")
	// ErrSponsorFieldsMissing is returned when sponsorship fields are incomplete.
	ErrSponsorFieldsMissing = errors.New("sponsor and nonzero SponsorFlags must be supplied together")
	// ErrInvalidSponsor is returned when Sponsor is not a valid account address.
	ErrInvalidSponsor = errors.New("invalid xrpl address for Sponsor")
	// ErrSponsorZero identifies both the Sponsor field and the zero-account condition.
	ErrSponsorZero = fmt.Errorf("%w: %w", ErrInvalidSponsor, ErrZeroAccountID)
	// ErrSponsorTagNotAllowed identifies both the Sponsor field and the forbidden tag.
	ErrSponsorTagNotAllowed = fmt.Errorf("%w: %w", ErrInvalidSponsor, ErrAccountIDTagNotAllowed)
	// ErrSponsorAccountConflict is returned when Sponsor and Account identify the same account.
	ErrSponsorAccountConflict = errors.New("sponsor and Account must be different accounts")
	// ErrInvalidSponsorFlags is returned for malformed or unsupported sponsor flags.
	ErrInvalidSponsorFlags = errors.New("SponsorFlags must be a nonzero uint32 containing only fee and reserve flags")
	// ErrReserveSponsorshipNotAllowed is returned for a transaction outside the reserve allow-list.
	ErrReserveSponsorshipNotAllowed = errors.New("reserve sponsorship is not allowed for this transaction type")
	// ErrSponsorDelegateConflict is returned for reserve sponsorship with Delegate.
	ErrSponsorDelegateConflict = errors.New("reserve sponsorship cannot be combined with Delegate")
	// ErrInnerBatchFeeSponsorship is returned for fee sponsorship on an inner Batch transaction.
	ErrInnerBatchFeeSponsorship = errors.New("inner Batch transactions cannot use fee sponsorship")
	// ErrInvalidSponsorSignature is returned for a malformed sponsor authorization object.
	ErrInvalidSponsorSignature = errors.New("invalid SponsorSignature")
	// ErrInnerBatchSponsorSignature is returned when an inner sponsor signature has
	// fields other than an optional empty SigningPubKey.
	// It also matches ErrInvalidSponsorSignature.
	ErrInnerBatchSponsorSignature = fmt.Errorf("%w: inner transaction permits only an optional empty SigningPubKey", ErrInvalidSponsorSignature)
	// ErrInvalidSponsee is returned when Sponsee is not a valid, distinct, tagless counterparty.
	ErrInvalidSponsee = errors.New("invalid Sponsee")
	// ErrInvalidCounterpartySponsor identifies an invalid SponsorshipSet counterparty.
	ErrInvalidCounterpartySponsor = errors.New("invalid CounterpartySponsor")
	// ErrSponsorshipAccountConflict is returned when a sponsorship counterparty matches Account.
	ErrSponsorshipAccountConflict = errors.New("sponsorship counterparty must differ from Account")
	// ErrSponsorshipSetCounterpartyConflict identifies missing or conflicting counterparties.
	ErrSponsorshipSetCounterpartyConflict = errors.New("SponsorshipSet requires exactly one of Sponsee and CounterpartySponsor")
	// ErrSponsorshipSetCounterpartyCannotModify identifies a sponsee attempting an update.
	ErrSponsorshipSetCounterpartyCannotModify = errors.New("CounterpartySponsor is only allowed when deleting a Sponsorship")
	// ErrSponsorshipSetDeleteConflict is returned for modification fields on a deletion.
	ErrSponsorshipSetDeleteConflict = errors.New("sponsorship deletion cannot include FeeAmountDelta, MaxFee, or RemainingOwnerCountDelta")
	// ErrSponsorshipSetEmptyUpdate is returned when no change is specified.
	ErrSponsorshipSetEmptyUpdate = errors.New("SponsorshipSet requires a modification field or flag")
	// ErrSponsorshipSetFeeAmountDelta identifies an invalid signed fee-budget delta.
	ErrSponsorshipSetFeeAmountDelta = errors.New("FeeAmountDelta must be nonzero canonical signed integer drops within the native XRP limit")
	// ErrSponsorshipSetMaxFee identifies a fee limit that exceeds the native XRP limit.
	ErrSponsorshipSetMaxFee = errors.New("MaxFee exceeds the native XRP limit")
	// ErrSponsorshipSetRemainingOwnerCountDelta identifies an explicit zero reserve delta.
	ErrSponsorshipSetRemainingOwnerCountDelta = errors.New("RemainingOwnerCountDelta must be nonzero when present")
	// ErrSponsorshipTransferObjectID identifies a malformed object selector.
	ErrSponsorshipTransferObjectID = errors.New("ObjectID must be a 64-character hexadecimal string")
	// ErrSponsorshipTransferSponsorNotAllowed identifies a sponsor supplied when ending sponsorship.
	ErrSponsorshipTransferSponsorNotAllowed = errors.New("ending sponsorship must omit Sponsor")
	// ErrSponsorshipTransferSponsorRequired identifies a missing sponsor for create or reassign.
	ErrSponsorshipTransferSponsorRequired = errors.New("creating or reassigning sponsorship requires Sponsor")
	// ErrSponsorshipTransferReserveRequired identifies a missing reserve sponsorship flag.
	ErrSponsorshipTransferReserveRequired = errors.New("creating or reassigning sponsorship requires spfSponsorReserve")
	// ErrSponsorshipTransferSponseeNotAllowed identifies a sponsee supplied for create or reassign.
	ErrSponsorshipTransferSponseeNotAllowed = errors.New("creating or reassigning sponsorship must omit Sponsee")
	// ErrSponsorshipTransferSignatureRequired identifies missing account-level sponsor authorization.
	ErrSponsorshipTransferSignatureRequired = errors.New("account-level sponsorship creation or reassignment requires SponsorSignature")
	// ErrAccountIDTagNotAllowed is returned when a tagged X-address is used in a field
	// that has no companion tag field to carry the tag. It aliases the binary-codec
	// sentinel so preflight and encoding report one error identity for this condition.
	ErrAccountIDTagNotAllowed = bctypes.ErrAccountIDTagNotAllowed
	// ErrDuplicateXAddressTag is returned when an X-address carries a tag and the matching
	// explicit tag field is also present. It aliases the binary-codec sentinel so preflight
	// and encoding report one error identity for this condition.
	ErrDuplicateXAddressTag = bctypes.ErrDuplicateXAddressTag
	// ErrInvalidInvoiceID is returned when the InvoiceID is not a valid 64-character hexadecimal string.
	ErrInvalidInvoiceID = errors.New("invalid InvoiceID, must be a valid 64-character hexadecimal string")
	// ErrInvalidCheckID is returned when the CheckID is not a valid 64-character hexadecimal string.
	ErrInvalidCheckID = errors.New("invalid CheckID, must be a valid 64-character hexadecimal string")
	// ErrInvalidCredentialIDs is returned when CredentialIDs does not contain one to eight distinct, nonzero 256-bit hexadecimal IDs.
	ErrInvalidCredentialIDs = errors.New("invalid credential IDs: must contain 1 to 8 distinct, nonzero 256-bit hexadecimal IDs")
	// ErrInvalidDestination is returned when the Destination field does not meet XRPL address standards.
	ErrInvalidDestination = errors.New("invalid xrpl address for Destination")
	// ErrDestinationZero is returned when Destination decodes to ACCOUNT_ZERO. It wraps both
	// ErrInvalidDestination and ErrZeroAccountID so a caller can match the field or the condition.
	ErrDestinationZero = fmt.Errorf("%w: %w", ErrInvalidDestination, ErrZeroAccountID)
	// ErrInvalidIssuer is returned when the issuer address is an invalid xrpl address.
	ErrInvalidIssuer = errors.New("invalid xrpl address for Issuer")
	// ErrInvalidOwner is returned when the Owner field does not meet XRPL address standards.
	ErrInvalidOwner = errors.New("invalid xrpl address for Owner")
	// ErrInvalidHexPublicKey is returned when PublicKey is not a hex-encoded 33-byte Ed25519 or compressed secp256k1 public key.
	ErrInvalidHexPublicKey = errors.New("invalid PublicKey, must be a hex-encoded 33-byte Ed25519 or compressed secp256k1 public key")
	// ErrInvalidTransactionType is returned when the TransactionType field is invalid or missing.
	ErrInvalidTransactionType = errors.New("invalid or missing TransactionType")
	// ErrInvalidFee is returned when Fee exceeds the native XRP limit.
	ErrInvalidFee = errors.New("invalid Fee: exceeds the native XRP limit")
	// ErrInvalidSubject is returned when the Subject field is an invalid xrpl address.
	ErrInvalidSubject = errors.New("invalid xrpl address for Subject")
	// ErrInvalidURI is returned when the URI is not a valid hexadecimal string.
	ErrInvalidURI = errors.New("invalid URI, must be a valid hexadecimal string")
	// ErrOwnerAccountConflict is returned when the owner is the same as the account.
	ErrOwnerAccountConflict = errors.New("owner must be different from the account")

	// ErrInvalidFlags is returned for unsupported or conflicting transaction flags.
	ErrInvalidFlags = errors.New("invalid flags")

	// ErrInvalidDestinationAddress is returned when the destination address is invalid.
	ErrInvalidDestinationAddress = errors.New("invalid destination address")

	// validations

	// ErrEmptyPath is returned when the path is empty.
	ErrEmptyPath = errors.New("path(s) should have at least one path")
	// ErrInvalidTokenCurrency is returned when an issued currency uses native XRP.
	ErrInvalidTokenCurrency = errors.New("invalid token currency: issued currency cannot be native XRP")
	// ErrInvalidTokenFields is returned when the issued currency object does not have the required fields (currency, issuer and value).
	ErrInvalidTokenFields = errors.New("issued currency object should have 3 fields: currency, issuer, value")
	// ErrInvalidPathStepCombination is returned when the path step is invalid. The fields combination is invalid.
	ErrInvalidPathStepCombination = errors.New("invalid path step, check the valid fields combination at https://xrpl.org/docs/concepts/tokens/fungible-tokens/paths#path-specifications")
	// ErrInvalidTokenValue is returned when the value field is not a valid positive number.
	ErrInvalidTokenValue = errors.New("value field should be a valid positive number")
	// ErrInvalidTokenType is returned when an issued currency is of type XRP.
	ErrInvalidTokenType = errors.New("an issued currency cannot be of type XRP")
	// ErrMissingTokenCurrency is returned when the currency field is missing for an issued currency.
	ErrMissingTokenCurrency = errors.New("currency field is missing for the issued currency")
	// ErrInvalidMPTType is returned when an MPT currency amount is not of type MPT.
	ErrInvalidMPTType = errors.New("an MPT currency amount must be of type MPT")
	// ErrMissingMPTIssuanceID is returned when the MPTIssuanceID field is missing for an MPT currency amount.
	ErrMissingMPTIssuanceID = errors.New("mpt_issuance_id field is missing for the MPT currency amount")
	// ErrInvalidMPTIssuanceID is returned when the MPTIssuanceID field is not a valid hex string.
	ErrInvalidMPTIssuanceID = errors.New("mpt_issuance_id field must be a valid hex string")
	// ErrInvalidMPTValue is returned when the value field is not a valid positive integer in the range 0 to 0x7FFFFFFFFFFFFFFF.
	ErrInvalidMPTValue = errors.New("value field should be a valid positive integer in the range 0 to 0x7FFFFFFFFFFFFFFF for MPT currency amount")
	// ErrInvalidAssetFields is returned when the asset object does not have the required fields (currency, or currency and issuer).
	ErrInvalidAssetFields = errors.New("asset object should have at least one field 'currency', or two fields 'currency' and 'issuer'")
	// ErrMissingAssetCurrency is returned when the currency field is missing for an asset.
	ErrMissingAssetCurrency = errors.New("currency field is required for an asset")
	// ErrInvalidAssetIssuer is returned when the issuer field is invalid for an asset.
	ErrInvalidAssetIssuer = errors.New("invalid asset issuer")
	// ErrInvalidMPTIssuanceIDAsset is returned when an MPT asset has invalid fields (non-hex ID, or currency/issuer set).
	ErrInvalidMPTIssuanceIDAsset = errors.New("MPT asset must have only a valid hex mpt_issuance_id, with no currency or issuer")

	// validations_xrpl_objects

	// ErrMemoShouldHaveAtLeastOneField is returned when a memo object is empty.
	ErrMemoShouldHaveAtLeastOneField = errors.New("memo object should have at least one field, MemoData, MemoFormat or MemoType")
	// ErrMemoDataShouldBeHex is returned when MemoData is not a hexadecimal string.
	ErrMemoDataShouldBeHex = errors.New("memoData should be a hexadecimal string")
	// ErrMemoFormatShouldBeHex is returned when MemoFormat is not a hexadecimal string.
	ErrMemoFormatShouldBeHex = errors.New("memoFormat should be a hexadecimal string")
	// ErrMemoTypeShouldBeHex is returned when MemoType is not a hexadecimal string.
	ErrMemoTypeShouldBeHex = errors.New("memoType should be a hexadecimal string")
	// ErrSignerShouldHaveThreeFields is returned when a Signer object doesn't have exactly 3 fields.
	ErrSignerShouldHaveThreeFields = errors.New("signers: Signer should have 3 fields: Account, TxnSignature, SigningPubKey")
	// ErrSignerAccountShouldBeString is returned when the Account field in a Signer is not a valid string.
	ErrSignerAccountShouldBeString = errors.New("signers: Account should be a string")
	// ErrSignerAccountZero is returned when the Account field in a Signer decodes to
	// ACCOUNT_ZERO. It wraps ErrZeroAccountID so a caller can match the field or the condition.
	ErrSignerAccountZero = fmt.Errorf("signers: Account cannot be ACCOUNT_ZERO: %w", ErrZeroAccountID)
	// ErrSignerAccountTagNotAllowed is returned when the Account field in a Signer is an
	// X-address with an embedded tag. It wraps ErrAccountIDTagNotAllowed so a caller can
	// match the field or the condition.
	ErrSignerAccountTagNotAllowed = fmt.Errorf("signers: Account X-address cannot contain a tag: %w", ErrAccountIDTagNotAllowed)
	// ErrSignerTxnSignatureShouldBeNonEmpty is returned when TxnSignature in a Signer is empty.
	ErrSignerTxnSignatureShouldBeNonEmpty = errors.New("signers: TxnSignature should be a non-empty string")
	// ErrSignerSigningPubKeyShouldBeNonEmpty is returned when SigningPubKey in a Signer is empty.
	ErrSignerSigningPubKeyShouldBeNonEmpty = errors.New("signers: SigningPubKey should be a non-empty string")
	// ErrInvalidDomainID is returned when the provided DomainID is invalid.
	ErrInvalidDomainID = errors.New("invalid DomainID value")

	// trust set

	// ErrTrustSetMissingLimitAmount is returned when the LimitAmount field is not set on a TrustSet transaction.
	ErrTrustSetMissingLimitAmount = errors.New("missing field LimitAmount")

	// signer list set

	// ErrInvalidSignerEntries is returned when the number of signer entries is outside the allowed range.
	ErrInvalidSignerEntries = errors.New("invalid number of signer entries")
	// ErrInvalidWalletLocator is returned when a SignerEntry's WalletLocator is not a valid hexadecimal string.
	ErrInvalidWalletLocator = errors.New("invalid WalletLocator in SignerEntry, must be a hexadecimal string")
	// ErrInvalidSignerAccount is returned when a SignerEntry's Account is not a valid XRPL address.
	ErrInvalidSignerAccount = errors.New("invalid Account in SignerEntry")
	// ErrDuplicateSignerAccount is returned when a signer account appears more than once.
	ErrDuplicateSignerAccount = errors.New("duplicate signer account in SignerEntries")
	// ErrSignerAccountMatchesAccount is returned when a signer account matches the transaction account.
	ErrSignerAccountMatchesAccount = errors.New("signer account must not match transaction account")
	// ErrInvalidSignerWeight is returned when a SignerEntry's SignerWeight is invalid.
	ErrInvalidSignerWeight = errors.New("invalid SignerWeight in SignerEntry")
	// ErrSignerQuorumGreaterThanSumOfSignerWeights is returned when SignerQuorum exceeds sum of all SignerWeights.
	ErrSignerQuorumGreaterThanSumOfSignerWeights = errors.New("signerQuorum must be less than or equal to the sum of all SignerWeights")
	// ErrInvalidQuorumAndEntries is returned when SignerEntries is non-empty while SignerQuorum is zero.
	ErrInvalidQuorumAndEntries = errors.New("signerEntries must be empty when the SignerQuorum is set to 0 to delete a signer list")

	// ErrInvalidRegularKey is returned when the RegularKey field contains an invalid XRPL address.
	ErrInvalidRegularKey = errors.New("invalid xrpl address for the RegularKey field")
	// ErrRegularKeyMatchesAccount is returned when the regular key address matches the account address.
	ErrRegularKeyMatchesAccount = errors.New("regular key must not match the account address")

	// permissioned domain

	// ErrMissingDomainID is returned when the required DomainID field is missing.
	ErrMissingDomainID = errors.New("missing required field: DomainID")

	// payment

	// ErrPartialPaymentFlagRequired is returned when the TfPartialPayment flag is required but not set.
	ErrPartialPaymentFlagRequired = errors.New("flag TfPartialPayment required with DeliverMin")
	// ErrSponsorCreatedAccountInvalidFlags is returned for incompatible sponsored account creation flags.
	ErrSponsorCreatedAccountInvalidFlags = errors.New("TfSponsorCreatedAccount cannot be combined with TfRippleNotDirect, TfPartialPayment, or TfLimitQuality")
	// ErrSponsorCreatedAccountInvalidFields is returned when sponsored account creation includes SendMax or Paths.
	ErrSponsorCreatedAccountInvalidFields = errors.New("TfSponsorCreatedAccount cannot be combined with SendMax or Paths")
	// ErrSponsorCreatedAccountRequiresXRP is returned when sponsored account creation uses a non-XRP Amount.
	ErrSponsorCreatedAccountRequiresXRP = errors.New("TfSponsorCreatedAccount requires a native XRP Amount")

	// ErrInvalidExpiration indicates the expiration time must be either later than the current time plus the SettleDelay of the channel, or the existing Expiration of the channel.
	//
	// Deprecated: PaymentChannelFund.Validate no longer checks Expiration against local wall-clock time; expiration bounds are validated by the ledger.
	ErrInvalidExpiration = errors.New("expiration time must be either later than the current time plus the SettleDelay of the channel, or the existing Expiration of the channel")

	// ErrInvalidChannel is returned when Channel is empty, all zeros, or not a 64-character hexadecimal string.
	ErrInvalidChannel = errors.New("invalid Channel, must be a non-zero 64-character hexadecimal string")
	// ErrPaymentChannelClaimConflictingFlags is returned when TfClose and TfRenew are both set.
	// It wraps ErrInvalidFlags so callers can match either error with errors.Is.
	ErrPaymentChannelClaimConflictingFlags = fmt.Errorf("payment channel claim: TfClose and TfRenew cannot both be set: %w", ErrInvalidFlags)
	// ErrPaymentChannelClaimInvalidBalance is returned when Balance exceeds the native XRP limit.
	ErrPaymentChannelClaimInvalidBalance = errors.New("payment channel claim: Balance exceeds the native XRP limit")
	// ErrPaymentChannelClaimInvalidAmount is returned when Amount exceeds the native XRP limit.
	ErrPaymentChannelClaimInvalidAmount = errors.New("payment channel claim: Amount exceeds the native XRP limit")
	// ErrPaymentChannelClaimBalanceExceedsAmount is returned when Balance exceeds the supplied Amount.
	ErrPaymentChannelClaimBalanceExceedsAmount = errors.New("payment channel claim: Balance exceeds Amount")
	// ErrPaymentChannelClaimSignatureRequiresBalance is returned when a signed claim omits Balance.
	ErrPaymentChannelClaimSignatureRequiresBalance = errors.New("payment channel claim: Signature requires Balance")
	// ErrPaymentChannelClaimSignatureRequiresPublicKey is returned when a signed claim omits PublicKey.
	ErrPaymentChannelClaimSignatureRequiresPublicKey = errors.New("payment channel claim: Signature requires PublicKey")
	// ErrPaymentChannelCreateInvalidAmount is returned when Amount is zero or exceeds the native XRP limit.
	ErrPaymentChannelCreateInvalidAmount = errors.New("payment channel create: Amount must be positive and within the native XRP limit")
	// ErrPaymentChannelFundInvalidAmount is returned when Amount is zero or exceeds the native XRP limit.
	ErrPaymentChannelFundInvalidAmount = errors.New("payment channel fund: Amount must be positive and within the native XRP limit")
	// ErrInvalidSignature is returned when the Signature is not a valid hexadecimal string.
	ErrInvalidSignature = errors.New("invalid Signature, must be a valid hexadecimal string")

	// offer

	// ErrTfHybridCannotBeSetWithoutDomainID is returned if a OfferCreate has TfHybrid enabled and no DomainID set.
	ErrTfHybridCannotBeSetWithoutDomainID = errors.New("flag TfHybrid must have a valid DomainID")

	// nft

	// ErrInvalidTransferFee is returned when the transferFee is not between 0 and 50000 inclusive.
	ErrInvalidTransferFee = errors.New("transferFee must be between 0 and 50000 inclusive")
	// ErrIssuerAccountConflict is returned when the issuer is the same as the account.
	ErrIssuerAccountConflict = errors.New("issuer cannot be the same as the account")
	// ErrTransferFeeRequiresTransferableFlag is returned when the transferFee is set without the TfTransferable flag.
	ErrTransferFeeRequiresTransferableFlag = errors.New("transferFee can only be set if the TfTransferable flag is enabled")
	// ErrAmountRequiredWithExpirationOrDestination is returned when Expiration or Destination is set without Amount.
	ErrAmountRequiredWithExpirationOrDestination = errors.New("amount is required when Expiration or Destination is present")

	// ErrOwnerPresentForSellOffer is returned when the owner is present for a sell offer.
	ErrOwnerPresentForSellOffer = errors.New("owner must not be present for a sell offer")
	// ErrOwnerNotPresentForBuyOffer is returned when the owner is not present for a buy offer.
	ErrOwnerNotPresentForBuyOffer = errors.New("owner must be present for a buy offer")

	// ErrEmptyNFTokenOffers is returned when the NFTokenOffers array contains no entries.
	ErrEmptyNFTokenOffers = errors.New("the NFTokenOffers array must have at least one entry")

	// ErrInvalidNFTokenID is returned when the NFTokenID is not a 256-bit hexadecimal value.
	ErrInvalidNFTokenID = errors.New("invalid NFTokenID, must be a 64-character hexadecimal string")

	// ErrNFTokenBrokerFeeZero is returned when NFTokenBrokerFee is zero.
	ErrNFTokenBrokerFeeZero = errors.New("nftoken accept offer: NFTokenBrokerFee cannot be zero")
	// ErrMissingOffer is returned when at least one of NFTokenSellOffer or NFTokenBuyOffer is not set.
	ErrMissingOffer = errors.New("at least one of NFTokenSellOffer or NFTokenBuyOffer must be set")
	// ErrMissingBothOffers is returned when NFTokenBrokerFee is set but neither NFTokenSellOffer nor NFTokenBuyOffer are set (brokered mode).
	ErrMissingBothOffers = errors.New("when NFTokenBrokerFee is set (brokered mode), both NFTokenSellOffer and NFTokenBuyOffer must be set")

	// mpt

	// ErrMPTokenIssuanceSetFlags is returned when both TfMPTLock and TfMPTUnlock flags are enabled simultaneously.
	ErrMPTokenIssuanceSetFlags = errors.New("mptoken issuance set: TfMPTLock and TfMPTUnlock flags cannot both be enabled")

	// ErrInvalidMPTokenIssuanceIDDestroy is returned when the MPTokenIssuanceID is empty or invalid in MPTokenIssuanceDestroy.
	ErrInvalidMPTokenIssuanceIDDestroy = errors.New("mptoken issuance destroy: invalid MPTokenIssuanceID")
	// ErrInvalidMPTokenIssuanceIDSet is returned when the MPTokenIssuanceID is empty or invalid in MPTokenIssuanceSet.
	ErrInvalidMPTokenIssuanceIDSet = errors.New("mptoken issuance set: invalid MPTokenIssuanceID")
	// ErrInvalidMPTokenIssuanceIDAuthorize is returned when the MPTokenIssuanceID is empty or invalid in MPTokenAuthorize.
	ErrInvalidMPTokenIssuanceIDAuthorize = errors.New("mptoken authorize: invalid MPTokenIssuanceID")

	// ErrTransferFeeRequiresCanTransfer is returned when TransferFee is set without enabling TfMPTCanTransfer flag.
	ErrTransferFeeRequiresCanTransfer = errors.New("mptoken issuance create: TransferFee cannot be provided without enabling TfMPTCanTransfer flag")
	// ErrInvalidMPTokenMetadata is returned when MPTokenMetadata is not a valid hex string or exceeds size limit.
	ErrInvalidMPTokenMetadata = errors.New("mptoken issuance create: MPTokenMetadata must be a valid hex string and at most 1024 bytes")

	// ErrHolderAccountConflict is returned when the holder account is the same as the issuing account.
	ErrHolderAccountConflict = errors.New("holder must be different from the account")

	// ErrMPTIssuanceCreateMaximumAmountInvalid is returned when MaximumAmount is outside 1..2^63-1.
	ErrMPTIssuanceCreateMaximumAmountInvalid = errors.New("mptoken issuance create: MaximumAmount must be between 1 and 9223372036854775807")
	// ErrMPTIssuanceCreateImmutableFlagsZero is returned when ImmutableFlags is set to zero in MPTokenIssuanceCreate.
	ErrMPTIssuanceCreateImmutableFlagsZero = errors.New("mptoken issuance create: ImmutableFlags cannot be zero")
	// ErrMPTIssuanceCreateInvalidImmutableFlags is returned when ImmutableFlags contains unsupported bits.
	ErrMPTIssuanceCreateInvalidImmutableFlags = errors.New("mptoken issuance create: ImmutableFlags contains unsupported flags")
	// ErrMPTIssuanceCreateTransferFeeWithConfidentialBalance is returned when a non-zero transfer fee is used with confidential balances.
	ErrMPTIssuanceCreateTransferFeeWithConfidentialBalance = errors.New("mptoken issuance create: TransferFee cannot be non-zero when TfMPTCanHoldConfidentialBalance is set")
	// ErrMPTIssuanceCreateDomainIDInvalid is returned when DomainID is not a valid 64-character hexadecimal string.
	ErrMPTIssuanceCreateDomainIDInvalid = errors.New("mptoken issuance create: DomainID must be a valid 64-character hexadecimal string")
	// ErrMPTIssuanceCreateDomainIDRequiresRequireAuth is returned when DomainID is set without enabling TfMPTRequireAuth flag.
	ErrMPTIssuanceCreateDomainIDRequiresRequireAuth = errors.New("mptoken issuance create: DomainID requires TfMPTRequireAuth flag to be set")
	// ErrMPTIssuanceSetInvalidFlags is returned when Flags contains unsupported bits.
	ErrMPTIssuanceSetInvalidFlags = errors.New("mptoken issuance set: Flags contains unsupported flags")
	// ErrMPTIssuanceSetEmpty is returned when no operation is specified.
	ErrMPTIssuanceSetEmpty = errors.New("mptoken issuance set: at least one of Flags, ImmutableFlags, MPTokenMetadata, TransferFee, DomainID, IssuerEncryptionKey, or AuditorEncryptionKey must be set")
	// ErrMPTIssuanceSetHolderMutuallyExclusive is returned when Holder is set together with a mutation or DomainID.
	ErrMPTIssuanceSetHolderMutuallyExclusive = errors.New("mptoken issuance set: Holder is mutually exclusive with capability flags/ImmutableFlags/MPTokenMetadata/TransferFee/DomainID")
	// ErrMPTIssuanceSetFlagsMutuallyExclusive is returned when lock or unlock is set together with a mutation.
	ErrMPTIssuanceSetFlagsMutuallyExclusive = errors.New("mptoken issuance set: lock or unlock is mutually exclusive with capability flags/ImmutableFlags/MPTokenMetadata/TransferFee")
	// ErrMPTIssuanceSetImmutableFlagsZero is returned when ImmutableFlags is set to zero.
	ErrMPTIssuanceSetImmutableFlagsZero = errors.New("mptoken issuance set: ImmutableFlags cannot be zero")
	// ErrMPTIssuanceSetInvalidImmutableFlags is returned when ImmutableFlags contains unsupported bits.
	ErrMPTIssuanceSetInvalidImmutableFlags = errors.New("mptoken issuance set: ImmutableFlags contains unsupported flags")
	// ErrMPTIssuanceSetTransferFeeWithConfidentialBalance is returned when a non-zero transfer fee is enabled with confidential balances.
	ErrMPTIssuanceSetTransferFeeWithConfidentialBalance = errors.New("mptoken issuance set: TransferFee cannot be non-zero when TfMPTSetCanHoldConfidentialBalance is set")
	// ErrMPTIssuanceSetDomainIDInvalid is returned when DomainID is not a valid 64-character hexadecimal string.
	ErrMPTIssuanceSetDomainIDInvalid = errors.New("mptoken issuance set: DomainID must be a valid 64-character hexadecimal string")
	// ErrMPTIssuanceSetKeyConflict is returned when encryption keys are set together with Holder.
	ErrMPTIssuanceSetKeyConflict = errors.New("mptoken issuance set: encryption keys cannot be set together with Holder")
	// ErrMPTIssuanceSetAuditorRequiresIssuerKey is returned when AuditorEncryptionKey is set without IssuerEncryptionKey.
	ErrMPTIssuanceSetAuditorRequiresIssuerKey = errors.New("mptoken issuance set: AuditorEncryptionKey requires IssuerEncryptionKey to be set")
	// ErrMPTIssuanceSetInvalidEncryptionKey is returned when an encryption key is not a valid compressed secp256k1 point.
	ErrMPTIssuanceSetInvalidEncryptionKey = errors.New("mptoken issuance set: encryption key must be a valid 33-byte compressed secp256k1 point")

	// escrow

	// ErrEscrowFinishMissingOwner is returned when the Owner field is missing in an EscrowFinish transaction.
	ErrEscrowFinishMissingOwner = errors.New("escrow finish: missing owner")
	// ErrEscrowFinishMissingOfferSequence is returned when the OfferSequence is zero in an EscrowFinish transaction.
	ErrEscrowFinishMissingOfferSequence = errors.New("escrow finish: missing offer sequence")
	// ErrEscrowFinishInvalidCondition is returned when the Condition field is set but not a valid hexadecimal string.
	ErrEscrowFinishInvalidCondition = errors.New("escrow finish: Condition must be a valid hexadecimal string")
	// ErrEscrowFinishInvalidFulfillment is returned when the Fulfillment field is set but not a valid hexadecimal string.
	ErrEscrowFinishInvalidFulfillment = errors.New("escrow finish: Fulfillment must be a valid hexadecimal string")

	// ErrEscrowCreateInvalidDestinationAddress is returned when the destination address for EscrowCreate is invalid.
	ErrEscrowCreateInvalidDestinationAddress = errors.New("escrow create: invalid destination address")
	// ErrEscrowCreateZeroAmount is returned when the Amount field is zero.
	ErrEscrowCreateZeroAmount = errors.New("escrow create: amount must be non-zero")
	// ErrEscrowCreateNoConditionOrFinishAfterSet is returned when both Condition and FinishAfter are unset.
	ErrEscrowCreateNoConditionOrFinishAfterSet = errors.New("escrow create: either Condition or FinishAfter must be specified")
	// ErrEscrowCreateInvalidCondition is returned when the Condition field is set but not a valid hexadecimal string.
	ErrEscrowCreateInvalidCondition = errors.New("escrow create: Condition must be a valid hexadecimal string")

	// ErrEscrowCancelMissingOwner indicates the Owner field is missing when canceling an escrow.
	ErrEscrowCancelMissingOwner = errors.New("escrow cancel: missing owner")
	// ErrEscrowCancelMissingOfferSequence indicates the OfferSequence field is missing when canceling an escrow.
	ErrEscrowCancelMissingOfferSequence = errors.New("escrow cancel: missing offer sequence")

	// did

	// ErrDIDSetMustSetEitherDataOrDIDDocumentOrURI is returned when Data, DIDDocument, and URI are all unset in a DIDSet transaction.
	ErrDIDSetMustSetEitherDataOrDIDDocumentOrURI = errors.New("did set: must set either Data, DIDDocument, or URI")
	// ErrDIDSetInvalidData is returned when Data is not a valid hex string or exceeds 256 bytes.
	ErrDIDSetInvalidData = errors.New("did set: Data must be a valid hex string and at most 256 bytes")
	// ErrDIDSetInvalidDIDDocument is returned when DIDDocument is not a valid hex string or exceeds 256 bytes.
	ErrDIDSetInvalidDIDDocument = errors.New("did set: DIDDocument must be a valid hex string and at most 256 bytes")
	// ErrDIDSetInvalidURI is returned when URI is not a valid hex string or exceeds 256 bytes.
	ErrDIDSetInvalidURI = errors.New("did set: URI must be a valid hex string and at most 256 bytes")

	// deposit preauth

	// ErrDepositPreauthInvalidAuthorize is returned when the Authorize address is invalid.
	ErrDepositPreauthInvalidAuthorize = errors.New("deposit preauth: invalid Authorize")
	// ErrDepositPreauthInvalidUnauthorize is returned when the Unauthorize address is invalid.
	ErrDepositPreauthInvalidUnauthorize = errors.New("deposit preauth: invalid Unauthorize")
	// ErrDepositPreauthInvalidAuthorizeCredentials is returned when an AuthorizeCredentials entry is invalid.
	ErrDepositPreauthInvalidAuthorizeCredentials = errors.New("deposit preauth: invalid AuthorizeCredentials")
	// ErrDepositPreauthInvalidUnauthorizeCredentials is returned when an UnauthorizeCredentials entry is invalid.
	ErrDepositPreauthInvalidUnauthorizeCredentials = errors.New("deposit preauth: invalid UnauthorizeCredentials")
	// ErrDepositPreauthMustSetOnlyOneField is returned when more than one preauth field is set.
	ErrDepositPreauthMustSetOnlyOneField = errors.New("deposit preauth: must set only one field (Authorize or AuthorizeCredentials or Unauthorize or UnauthorizeCredentials)")
	// ErrDepositPreauthAuthorizeCannotBeSender is returned when Authorize equals the sender's account.
	ErrDepositPreauthAuthorizeCannotBeSender = errors.New("deposit preauth: Authorize cannot be the same as the sender's account")
	// ErrDepositPreauthUnauthorizeCannotBeSender is returned when Unauthorize equals the sender's account.
	ErrDepositPreauthUnauthorizeCannotBeSender = errors.New("deposit preauth: Unauthorize cannot be the same as the sender's account")

	// delegate set

	// ErrDelegateSetAuthorizeAccountConflict is returned when the Authorize account matches the Account.
	ErrDelegateSetAuthorizeAccountConflict = errors.New("authorize account cannot be the same as the Account")
	// ErrDelegateSetPermissionMalformed is returned when the Permissions array is absent.
	ErrDelegateSetPermissionMalformed = errors.New("permissions array is required")
	// ErrDelegateSetPermissionsMaxLength is returned when the Permissions array exceeds the maximum length.
	ErrDelegateSetPermissionsMaxLength = errors.New("permissions array cannot exceed maximum length")
	// ErrDelegateSetEmptyPermissionValue is returned when a permission value is empty or undefined.
	ErrDelegateSetEmptyPermissionValue = errors.New("permission value cannot be empty")
	// ErrDelegateSetInvalidPermissionValue is returned when a permission value is not a recognized delegatable permission.
	ErrDelegateSetInvalidPermissionValue = errors.New("invalid permission value")
	// ErrDelegateSetNonDelegatableTransaction is returned when trying to delegate a non-delegatable transaction type.
	ErrDelegateSetNonDelegatableTransaction = errors.New("cannot delegate non-delegatable transaction types")
	// ErrDelegateSetDuplicatePermissions is returned when the same permission is specified multiple times.
	ErrDelegateSetDuplicatePermissions = errors.New("duplicate permissions are not allowed")

	// credential

	// ErrInvalidCredentialURI is returned when the URI field does not meet the maximum allowed hex-encoded length of 512 characters (256 bytes).
	ErrInvalidCredentialURI = errors.New("credential create: invalid URI, must have a maximum hex string length of 512 characters (256 bytes)")

	// clawback

	// ErrClawbackMissingAmount is returned when the Amount field is not set.
	ErrClawbackMissingAmount = errors.New("clawback: missing field Amount")
	// ErrClawbackInvalidAmount is returned when Amount is not a valid, non-zero issued-currency or MPT amount.
	ErrClawbackInvalidAmount = errors.New("clawback: invalid Amount")
	// ErrClawbackMPTIssuerMismatch is returned when Account is not the issuer encoded in an MPT issuance ID.
	ErrClawbackMPTIssuerMismatch = errors.New("clawback: Account must match the issuer encoded in Amount.mpt_issuance_id")
	// ErrClawbackHolderNotAllowed is returned when Holder is set for an issued-currency clawback.
	ErrClawbackHolderNotAllowed = errors.New("clawback: Holder must be omitted for an issued-currency Amount")
	// ErrClawbackMissingHolder is returned when Holder is not set for an MPT clawback.
	ErrClawbackMissingHolder = errors.New("clawback: Holder is required for an MPT Amount")
	// ErrClawbackInvalidHolder is returned when Holder is not a valid XRPL address.
	ErrClawbackInvalidHolder = errors.New("clawback: invalid Holder")
	// ErrClawbackHolderTagNotAllowed is returned when Holder is an X-address with an embedded tag.
	// It wraps ErrAccountIDTagNotAllowed so a caller can match the field or the condition.
	ErrClawbackHolderTagNotAllowed = fmt.Errorf("clawback: Holder X-address cannot contain a tag: %w", ErrAccountIDTagNotAllowed)
	// ErrClawbackSameAccount is returned when an IOU clawback issuer targets itself as the holder.
	ErrClawbackSameAccount = errors.New("clawback: Account and Amount.issuer cannot be the same")
	// ErrClawbackSameHolder is returned when an MPT clawback issuer targets itself as the holder.
	ErrClawbackSameHolder = errors.New("clawback: Account and Holder cannot be the same")

	// check

	// ErrAmountOrDeliverMinNotProvided is returned when neither Amount nor DeliverMin is provided.
	ErrAmountOrDeliverMinNotProvided = errors.New("check cash: either Amount or DeliverMin must be provided")
	// ErrMutuallyExclusiveAmountDeliverMin is returned when both Amount and DeliverMin are provided.
	ErrMutuallyExclusiveAmountDeliverMin = errors.New("check cash: both Amount and DeliverMin cannot be provided")

	// batch

	// ErrBatchRawTransactionsCount is returned when RawTransactions does not contain 2 through 8 inner transactions.
	ErrBatchRawTransactionsCount = errors.New("RawTransactions must contain between 2 and 8 transactions")
	// ErrBatchRawTransactionsEmpty is a compatibility alias for ErrBatchRawTransactionsCount.
	ErrBatchRawTransactionsEmpty = ErrBatchRawTransactionsCount

	// balance

	errLowLimitIssuerNotFound        = errors.New("low limit issuer not found")
	errHighLimitIssuerNotFound       = errors.New("high limit issuer not found")
	errBalanceCurrencyNotFound       = errors.New("balance currency not found")
	errInvalidBalanceValue           = errors.New("invalid balance value")
	errAccountNotFoundForXRPQuantity = errors.New("account not found for XRP quantity")

	// amm

	// ErrAMMAtLeastOneAssetMustBeSet is returned when no deposit asset is specified in the AMM deposit.
	ErrAMMAtLeastOneAssetMustBeSet = errors.New("at least one of the assets must be set")

	// ErrAMMMustSetAmountWithAmount2 is returned when Amount2 is set without Amount.
	ErrAMMMustSetAmountWithAmount2 = errors.New("must set Amount with Amount2")
	// ErrAMMMustSetAmountWithEPrice is returned when EPrice is set without Amount.
	ErrAMMMustSetAmountWithEPrice = errors.New("must set Amount with EPrice")

	// ErrInvalidHolder is returned when the holder is invalid.
	ErrInvalidHolder = errors.New("invalid holder")
	// ErrInvalidAmountIssuer is returned when the amount issuer is invalid.
	ErrInvalidAmountIssuer = errors.New("invalid amount issuer")

	// ErrAMMAtLeastOneAssetMustBeNonXRP is returned when both assets are XRP; at least one asset must be non-XRP.
	ErrAMMAtLeastOneAssetMustBeNonXRP = errors.New("at least one of the assets must be non-XRP")
	// ErrAMMDuplicateAssets is returned when both AMM assets identify the same asset.
	ErrAMMDuplicateAssets = errors.New("AMM assets must be distinct")
	// ErrAMMAuthAccountsTooMany is returned when more than four AuthAccount objects are provided.
	ErrAMMAuthAccountsTooMany = errors.New("authAccounts should have at most 4 AuthAccount objects")
	// ErrAMMDepositTradingFeeRequiresTwoAssetIfEmpty is returned when TradingFee is set on AMMDeposit without the TfTwoAssetIfEmpty flag.
	ErrAMMDepositTradingFeeRequiresTwoAssetIfEmpty = errors.New("amm deposit: TradingFee requires TfTwoAssetIfEmpty flag")
	// ErrAMMInvalidAuthAccount is returned when an AuthAccount entry contains an invalid XRPL address.
	ErrAMMInvalidAuthAccount = errors.New("invalid xrpl address for AuthAccount")

	// account

	// ErrAccountSetInvalidDomain is returned when Domain is not empty or a valid hex string of at most 256 bytes.
	ErrAccountSetInvalidDomain = errors.New("account set: Domain must be empty or a valid hex string of at most 256 bytes")
	// ErrAccountSetInvalidEmailHash is returned when EmailHash is not empty or a valid 32-character hexadecimal string.
	ErrAccountSetInvalidEmailHash = errors.New("account set: EmailHash must be empty or a valid 32-character hexadecimal string")
	// ErrAccountSetInvalidMessageKey is returned when MessageKey is not empty or a valid 33-byte hexadecimal public key.
	ErrAccountSetInvalidMessageKey = errors.New("account set: MessageKey must be empty or a valid 33-byte hexadecimal public key")

	// ErrAccountSetInvalidSetFlag is returned when SetFlag is not a valid AccountSet flag.
	ErrAccountSetInvalidSetFlag = fmt.Errorf(
		"account set: SetFlag must be 0 or a valid AccountSet flag (%d-%d, excluding %d reserved for Hooks)",
		AsfRequireDest, AsfAllowTrustLineLocking, reservedAccountSetFlagHooks,
	)
	// ErrAccountSetInvalidClearFlag is returned when ClearFlag is not a valid AccountSet flag.
	ErrAccountSetInvalidClearFlag = fmt.Errorf(
		"account set: ClearFlag must be 0 or a valid AccountSet flag (%d-%d, excluding %d reserved for Hooks)",
		AsfRequireDest, AsfAllowTrustLineLocking, reservedAccountSetFlagHooks,
	)
	// ErrAccountSetInvalidTransferRate is returned when TransferRate is outside the valid range.
	ErrAccountSetInvalidTransferRate = fmt.Errorf(
		"account set: TransferRate must be 0 or between %d and %d inclusive",
		MinTransferRate, MaxTransferRate,
	)
	// ErrAccountSetInvalidTickSize is returned when TickSize is outside the valid range (0 to 15 inclusive).
	ErrAccountSetInvalidTickSize = fmt.Errorf(
		"account set: TickSize must be 0 or an integer between %d and %d inclusive",
		MinTickSize, MaxTickSize,
	)
	// ErrAccountSetMutuallyExclusiveFlags is returned when SetFlag and ClearFlag have the same non-zero value.
	// rippled returns temINVALID in that case.
	ErrAccountSetMutuallyExclusiveFlags = errors.New("account set: SetFlag and ClearFlag must not be equal")

	// oracle

	// ErrOracleProviderInvalid is returned when an OracleSet Provider is not whole-byte hex of 1 to 256 bytes.
	ErrOracleProviderInvalid = errors.New("oracle set: Provider must be hex of 1 to 256 bytes")
	// ErrOracleURIInvalid is returned when an OracleSet URI is not whole-byte hex of 1 to 256 bytes.
	ErrOracleURIInvalid = errors.New("oracle set: URI must be hex of 1 to 256 bytes")
	// ErrOracleAssetClassInvalid is returned when an OracleSet AssetClass is not whole-byte hex of 1 to 16 bytes.
	ErrOracleAssetClassInvalid = errors.New("oracle set: AssetClass must be hex of 1 to 16 bytes")
	// ErrOracleLastUpdateTimeInvalid is returned when an OracleSet LastUpdateTime, in Unix seconds, is before the Ripple Epoch.
	ErrOracleLastUpdateTimeInvalid = errors.New("oracle set: LastUpdateTime must not be before the Ripple Epoch (946684800)")

	// loan

	// ErrInvalidCounterpartySignature is returned when a LoanSet CounterpartySignature has a malformed field, an
	// unsupported SigningPubKey, a TxnSignature without SigningPubKey, Signers together with a single signature field,
	// an invalid, duplicate, unsorted, or oversized Signers list, or any signature field in an inner Batch transaction.
	ErrInvalidCounterpartySignature = errors.New("loanSet: invalid CounterpartySignature")

	errCounterpartySignatureInnerBatchNotEmpty  = errors.New("an inner Batch transaction allows only an empty object")
	errCounterpartySignatureSignersConflict     = errors.New("signers cannot be combined with SigningPubKey or TxnSignature")
	errCounterpartySignatureUnsupportedPubKey   = errors.New("unsupported SigningPubKey")
	errCounterpartySignatureTxnSigNotHex        = errors.New("TxnSignature must be hex")
	errCounterpartySignatureTxnSigWithoutPubKey = errors.New("TxnSignature needs a SigningPubKey")
	// ErrLoanSetLoanBrokerIDRequired is returned when LoanBrokerID is not set on a LoanSet transaction.
	ErrLoanSetLoanBrokerIDRequired = errors.New("loanSet: LoanBrokerID is required")
	// ErrLoanSetLoanBrokerIDInvalid is returned when LoanBrokerID is not a valid non-zero 64-character hexadecimal string.
	ErrLoanSetLoanBrokerIDInvalid = errors.New("loanSet: LoanBrokerID must be a non-zero 64-character hexadecimal string")
	// ErrLoanSetPrincipalRequestedRequired is returned when PrincipalRequested is not set on a LoanSet transaction.
	ErrLoanSetPrincipalRequestedRequired = errors.New("loanSet: PrincipalRequested is required")
	// ErrLoanSetPrincipalRequestedInvalid is returned when PrincipalRequested is not a valid XRPL number.
	ErrLoanSetPrincipalRequestedInvalid = errors.New("loanSet: PrincipalRequested must be a valid XRPL number")
	// ErrLoanSetPrincipalRequestedNotPositive is returned when PrincipalRequested is not greater than 0.
	ErrLoanSetPrincipalRequestedNotPositive = errors.New("loanSet: PrincipalRequested must be greater than 0")
	// ErrLoanSetDataInvalid is returned when non-empty Data is not an even-length hex string up to 512 characters.
	ErrLoanSetDataInvalid = errors.New("loanSet: Data must be a valid even-length hex string up to 512 characters")
	// ErrLoanSetCounterpartyInvalid is returned when Counterparty is not a valid XRPL address.
	ErrLoanSetCounterpartyInvalid = errors.New("loanSet: Counterparty must be a valid XRPL address")
	// ErrLoanSetOverpaymentFeeInvalid is returned when OverpaymentFee is outside the valid range (0 to 100000 inclusive).
	ErrLoanSetOverpaymentFeeInvalid = errors.New("loanSet: OverpaymentFee must be between 0 and 100000 inclusive")
	// ErrLoanSetInterestRateInvalid is returned when InterestRate is outside the valid range (0 to 100000 inclusive).
	ErrLoanSetInterestRateInvalid = errors.New("loanSet: InterestRate must be between 0 and 100000 inclusive")
	// ErrLoanSetLateInterestRateInvalid is returned when LateInterestRate is outside the valid range (0 to 100000 inclusive).
	ErrLoanSetLateInterestRateInvalid = errors.New("loanSet: LateInterestRate must be between 0 and 100000 inclusive")
	// ErrLoanSetCloseInterestRateInvalid is returned when CloseInterestRate is outside the valid range (0 to 100000 inclusive).
	ErrLoanSetCloseInterestRateInvalid = errors.New("loanSet: CloseInterestRate must be between 0 and 100000 inclusive")
	// ErrLoanSetOverpaymentInterestRateInvalid is returned when OverpaymentInterestRate is outside the valid range (0 to 100000 inclusive).
	ErrLoanSetOverpaymentInterestRateInvalid = errors.New("loanSet: OverpaymentInterestRate must be between 0 and 100000 inclusive")
	// ErrLoanSetOverpaymentRateSumTooHigh is returned when TfLoanOverpayment is set and OverpaymentInterestRate plus OverpaymentFee is at least 100000 (100%).
	ErrLoanSetOverpaymentRateSumTooHigh = errors.New("loanSet: OverpaymentInterestRate plus OverpaymentFee must be below 100000 (100%) when TfLoanOverpayment is set")
	// ErrLoanSetInnerBatchCounterpartyRequired is returned when an inner Batch LoanSet omits Counterparty.
	ErrLoanSetInnerBatchCounterpartyRequired = errors.New("loanSet: Counterparty is required for inner Batch transactions")
	// ErrLoanSetPaymentIntervalInvalid is returned when PaymentInterval is less than 60.
	ErrLoanSetPaymentIntervalInvalid = errors.New("loanSet: PaymentInterval must be greater than or equal to 60")
	// ErrLoanSetGracePeriodInvalid is returned when GracePeriod is less than 60 or greater than PaymentInterval (60 if omitted).
	ErrLoanSetGracePeriodInvalid = errors.New("loanSet: GracePeriod must be between 60 and PaymentInterval (60 if omitted) inclusive")
	// ErrLoanSetPaymentTotalInvalid is returned when PaymentTotal is set to zero.
	ErrLoanSetPaymentTotalInvalid = errors.New("loanSet: PaymentTotal must be greater than 0")
	// ErrLoanSetLoanOriginationFeeInvalid is returned when LoanOriginationFee is not a valid XRPL number.
	ErrLoanSetLoanOriginationFeeInvalid = errors.New("loanSet: LoanOriginationFee must be a valid XRPL number")
	// ErrLoanSetLoanOriginationFeeOutOfRange is returned when LoanOriginationFee is negative or greater than PrincipalRequested.
	ErrLoanSetLoanOriginationFeeOutOfRange = errors.New("loanSet: LoanOriginationFee must be between 0 and PrincipalRequested inclusive")
	// ErrLoanSetLoanServiceFeeInvalid is returned when LoanServiceFee is not a valid XRPL number.
	ErrLoanSetLoanServiceFeeInvalid = errors.New("loanSet: LoanServiceFee must be a valid XRPL number")
	// ErrLoanSetLoanServiceFeeNegative is returned when LoanServiceFee is negative.
	ErrLoanSetLoanServiceFeeNegative = errors.New("loanSet: LoanServiceFee must be greater than or equal to 0")
	// ErrLoanSetLatePaymentFeeInvalid is returned when LatePaymentFee is not a valid XRPL number.
	ErrLoanSetLatePaymentFeeInvalid = errors.New("loanSet: LatePaymentFee must be a valid XRPL number")
	// ErrLoanSetLatePaymentFeeNegative is returned when LatePaymentFee is negative.
	ErrLoanSetLatePaymentFeeNegative = errors.New("loanSet: LatePaymentFee must be greater than or equal to 0")
	// ErrLoanSetClosePaymentFeeInvalid is returned when ClosePaymentFee is not a valid XRPL number.
	ErrLoanSetClosePaymentFeeInvalid = errors.New("loanSet: ClosePaymentFee must be a valid XRPL number")
	// ErrLoanSetClosePaymentFeeNegative is returned when ClosePaymentFee is negative.
	ErrLoanSetClosePaymentFeeNegative = errors.New("loanSet: ClosePaymentFee must be greater than or equal to 0")

	// ErrLoanDeleteLoanIDRequired is returned when LoanID is not set on a LoanDelete transaction.
	ErrLoanDeleteLoanIDRequired = errors.New("loanDelete: LoanID is required")
	// ErrLoanDeleteLoanIDInvalid is returned when LoanID is not a valid non-zero 64-character hexadecimal string.
	ErrLoanDeleteLoanIDInvalid = errors.New("loanDelete: LoanID must be a non-zero 64-character hexadecimal string")

	// ErrLoanManageLoanIDRequired is returned when LoanID is not set on a LoanManage transaction.
	ErrLoanManageLoanIDRequired = errors.New("loanManage: LoanID is required")
	// ErrLoanManageLoanIDInvalid is returned when LoanID is not a valid non-zero 64-character hexadecimal string.
	ErrLoanManageLoanIDInvalid = errors.New("loanManage: LoanID must be a non-zero 64-character hexadecimal string")
	// ErrLoanManageFlagsConflict is returned when more than one non-universal flag bit is set on a LoanManage transaction.
	// It wraps ErrInvalidFlags.
	ErrLoanManageFlagsConflict = fmt.Errorf("loanManage: at most one non-universal flag bit (TfLoanDefault, TfLoanImpair, or TfLoanUnimpair) can be set: %w", ErrInvalidFlags)

	// ErrLoanPayLoanIDRequired is returned when LoanID is not set on a LoanPay transaction.
	ErrLoanPayLoanIDRequired = errors.New("loanPay: LoanID is required")
	// ErrLoanPayLoanIDInvalid is returned when LoanID is not a valid non-zero 64-character hexadecimal string.
	ErrLoanPayLoanIDInvalid = errors.New("loanPay: LoanID must be a non-zero 64-character hexadecimal string")
	// ErrLoanPayAmountRequired is returned when Amount is not set on a LoanPay transaction.
	ErrLoanPayAmountRequired = errors.New("loanPay: Amount is required")
	// ErrLoanPayAmountZero is returned when Amount is zero on a LoanPay transaction.
	ErrLoanPayAmountZero = errors.New("loanPay: Amount must be greater than 0")
	// ErrLoanPayMutuallyExclusiveFlags is returned when more than one mutually exclusive LoanPay flag is set.
	// It wraps ErrInvalidFlags.
	ErrLoanPayMutuallyExclusiveFlags = fmt.Errorf("loanPay: at most one of TfLoanOverpayment, TfLoanFullPayment, TfLoanLatePayment flags can be set: %w", ErrInvalidFlags)

	// ErrLoanBrokerSetVaultIDRequired is returned when VaultID is not set on a LoanBrokerSet transaction.
	ErrLoanBrokerSetVaultIDRequired = errors.New("loanBrokerSet: VaultID is required")
	// ErrLoanBrokerSetVaultIDInvalid is returned when VaultID is not a valid non-zero 64-character hexadecimal string.
	ErrLoanBrokerSetVaultIDInvalid = errors.New("loanBrokerSet: VaultID must be a non-zero 64-character hexadecimal string")
	// ErrLoanBrokerSetLoanBrokerIDInvalid is returned when LoanBrokerID is not a valid non-zero 64-character hexadecimal string.
	ErrLoanBrokerSetLoanBrokerIDInvalid = errors.New("loanBrokerSet: LoanBrokerID must be a non-zero 64-character hexadecimal string")
	// ErrLoanBrokerSetImmutableFieldsOnUpdate is returned when fixed fields are specified together with LoanBrokerID.
	ErrLoanBrokerSetImmutableFieldsOnUpdate = errors.New("loanBrokerSet: ManagementFeeRate, CoverRateMinimum, and CoverRateLiquidation cannot be set when LoanBrokerID is provided")
	// ErrLoanBrokerSetDataInvalid is returned when non-empty Data is not an even-length hex string up to 512 characters.
	ErrLoanBrokerSetDataInvalid = errors.New("loanBrokerSet: Data must be a valid even-length hex string up to 512 characters")
	// ErrLoanBrokerSetManagementFeeRateInvalid is returned when ManagementFeeRate is outside the valid range (0 to 10000 inclusive).
	ErrLoanBrokerSetManagementFeeRateInvalid = errors.New("loanBrokerSet: ManagementFeeRate must be between 0 and 10000 inclusive")
	// ErrLoanBrokerSetDebtMaximumInvalid is returned when DebtMaximum is not a valid XRPL number.
	ErrLoanBrokerSetDebtMaximumInvalid = errors.New("loanBrokerSet: DebtMaximum must be a valid XRPL number")
	// ErrLoanBrokerSetDebtMaximumNegative is returned when DebtMaximum is negative.
	ErrLoanBrokerSetDebtMaximumNegative = errors.New("loanBrokerSet: DebtMaximum must be a non-negative value")
	// ErrLoanBrokerSetDebtMaximumTooHigh is returned when DebtMaximum exceeds the maximum MPT amount.
	ErrLoanBrokerSetDebtMaximumTooHigh = errors.New("loanBrokerSet: DebtMaximum must not exceed 9223372036854775807")
	// ErrLoanBrokerSetCoverRateMinimumInvalid is returned when CoverRateMinimum is outside the valid range (0 to 100000 inclusive).
	ErrLoanBrokerSetCoverRateMinimumInvalid = errors.New("loanBrokerSet: CoverRateMinimum must be between 0 and 100000 inclusive")
	// ErrLoanBrokerSetCoverRateLiquidationInvalid is returned when CoverRateLiquidation is outside the valid range (0 to 100000 inclusive).
	ErrLoanBrokerSetCoverRateLiquidationInvalid = errors.New("loanBrokerSet: CoverRateLiquidation must be between 0 and 100000 inclusive")
	// ErrLoanBrokerSetCoverRatesMismatch is returned when CoverRateMinimum and CoverRateLiquidation are not both zero or both non-zero.
	ErrLoanBrokerSetCoverRatesMismatch = errors.New("loanBrokerSet: CoverRateMinimum and CoverRateLiquidation must both be zero or both be non-zero")
	// ErrLoanBrokerSetDomainIDInvalid is returned when DomainID is not a valid 64-character hexadecimal string
	// (or is all zeros when creating a new LoanBroker). It wraps ErrInvalidDomainID.
	ErrLoanBrokerSetDomainIDInvalid = fmt.Errorf("loanBrokerSet: DomainID must be a valid 64-character hexadecimal string (non-zero when creating): %w", ErrInvalidDomainID)
	// ErrLoanBrokerSetDomainIDRequiresPrivateFlag is returned when DomainID is set on creation without the TfLoanBrokerPrivate flag.
	ErrLoanBrokerSetDomainIDRequiresPrivateFlag = errors.New("loanBrokerSet: DomainID requires the TfLoanBrokerPrivate flag to be set")
	// ErrLoanBrokerSetPrivateFlagImmutable is returned when TfLoanBrokerPrivate is set while modifying an existing LoanBroker.
	// It wraps ErrInvalidFlags.
	ErrLoanBrokerSetPrivateFlagImmutable = fmt.Errorf("loanBrokerSet: TfLoanBrokerPrivate flag cannot be set when modifying an existing LoanBroker: %w", ErrInvalidFlags)

	// ErrLoanBrokerDeleteLoanBrokerIDRequired is returned when LoanBrokerID is not set on a LoanBrokerDelete transaction.
	ErrLoanBrokerDeleteLoanBrokerIDRequired = errors.New("loanBrokerDelete: LoanBrokerID is required")
	// ErrLoanBrokerDeleteLoanBrokerIDInvalid is returned when LoanBrokerID is not a valid non-zero 64-character hexadecimal string.
	ErrLoanBrokerDeleteLoanBrokerIDInvalid = errors.New("loanBrokerDelete: LoanBrokerID must be a non-zero 64-character hexadecimal string")

	// ErrLoanBrokerCoverDepositLoanBrokerIDRequired is returned when LoanBrokerID is not set on a LoanBrokerCoverDeposit transaction.
	ErrLoanBrokerCoverDepositLoanBrokerIDRequired = errors.New("loanBrokerCoverDeposit: LoanBrokerID is required")
	// ErrLoanBrokerCoverDepositLoanBrokerIDInvalid is returned when LoanBrokerID is not a valid non-zero 64-character hexadecimal string.
	ErrLoanBrokerCoverDepositLoanBrokerIDInvalid = errors.New("loanBrokerCoverDeposit: LoanBrokerID must be a non-zero 64-character hexadecimal string")
	// ErrLoanBrokerCoverDepositAmountRequired is returned when Amount is not set on a LoanBrokerCoverDeposit transaction.
	ErrLoanBrokerCoverDepositAmountRequired = errors.New("loanBrokerCoverDeposit: Amount is required")
	// ErrLoanBrokerCoverDepositAmountZero is returned when Amount is zero on a LoanBrokerCoverDeposit transaction.
	ErrLoanBrokerCoverDepositAmountZero = errors.New("loanBrokerCoverDeposit: Amount must be greater than 0")

	// ErrLoanBrokerCoverWithdrawLoanBrokerIDRequired is returned when LoanBrokerID is not set on a LoanBrokerCoverWithdraw transaction.
	ErrLoanBrokerCoverWithdrawLoanBrokerIDRequired = errors.New("loanBrokerCoverWithdraw: LoanBrokerID is required")
	// ErrLoanBrokerCoverWithdrawLoanBrokerIDInvalid is returned when LoanBrokerID is not a valid non-zero 64-character hexadecimal string.
	ErrLoanBrokerCoverWithdrawLoanBrokerIDInvalid = errors.New("loanBrokerCoverWithdraw: LoanBrokerID must be a non-zero 64-character hexadecimal string")
	// ErrLoanBrokerCoverWithdrawAmountRequired is returned when Amount is not set on a LoanBrokerCoverWithdraw transaction.
	ErrLoanBrokerCoverWithdrawAmountRequired = errors.New("loanBrokerCoverWithdraw: Amount is required")
	// ErrLoanBrokerCoverWithdrawAmountZero is returned when Amount is zero on a LoanBrokerCoverWithdraw transaction.
	ErrLoanBrokerCoverWithdrawAmountZero = errors.New("loanBrokerCoverWithdraw: Amount must be greater than 0")

	// ErrLoanBrokerCoverClawbackLoanBrokerIDInvalid is returned when LoanBrokerID is not a valid non-zero 64-character hexadecimal string.
	ErrLoanBrokerCoverClawbackLoanBrokerIDInvalid = errors.New("loanBrokerCoverClawback: LoanBrokerID must be a non-zero 64-character hexadecimal string")
	// ErrLoanBrokerCoverClawbackAmountInvalidType is returned when Amount is not an IssuedCurrencyAmount or MPTCurrencyAmount.
	ErrLoanBrokerCoverClawbackAmountInvalidType = errors.New("loanBrokerCoverClawback: Amount must be an IssuedCurrencyAmount or MPTCurrencyAmount")
	// ErrLoanBrokerCoverClawbackAmountNegative is returned when Amount is negative.
	ErrLoanBrokerCoverClawbackAmountNegative = errors.New("loanBrokerCoverClawback: Amount must be >= 0")
	// ErrLoanBrokerCoverClawbackLoanBrokerIDOrAmountRequired is returned when neither LoanBrokerID nor Amount is provided.
	ErrLoanBrokerCoverClawbackLoanBrokerIDOrAmountRequired = errors.New("loanBrokerCoverClawback: Either LoanBrokerID or Amount is required")
	// ErrLoanBrokerCoverClawbackMPTRequiresLoanBrokerID is returned when an MPT Amount is specified without LoanBrokerID.
	ErrLoanBrokerCoverClawbackMPTRequiresLoanBrokerID = errors.New("loanBrokerCoverClawback: LoanBrokerID is required when Amount is an MPT")
	// ErrLoanBrokerCoverClawbackSameAccount is returned when Amount.issuer equals Account and LoanBrokerID is omitted.
	ErrLoanBrokerCoverClawbackSameAccount = errors.New("loanBrokerCoverClawback: Amount.issuer cannot be the same as Account when LoanBrokerID is omitted")
	// ErrLoanBrokerCoverClawbackIssuerZero is returned when Amount.issuer is ACCOUNT_ZERO and LoanBrokerID is omitted.
	// It wraps ErrInvalidIssuer and ErrZeroAccountID so callers can match either the field or the condition.
	ErrLoanBrokerCoverClawbackIssuerZero = fmt.Errorf("loanBrokerCoverClawback: Amount.issuer cannot be ACCOUNT_ZERO when LoanBrokerID is omitted: %w: %w", ErrInvalidIssuer, ErrZeroAccountID)

	// vault

	// ErrVaultCreateKindInvalid is returned for an unsupported vault kind.
	ErrVaultCreateKindInvalid = errors.New("vaultCreate: VaultKind must be 0 (open) or 1 (closed)")
	// ErrVaultCreateDatesRequired is returned when a closed vault omits either date.
	ErrVaultCreateDatesRequired = errors.New("vaultCreate: closed vaults require SubscriptionDate and RedemptionDate")
	// ErrVaultCreateDatesRequireClosedKind is returned for dates on an open vault.
	ErrVaultCreateDatesRequireClosedKind = errors.New("vaultCreate: dates require a closed vault")
	// ErrVaultCreateInvestmentPeriodInvalid is returned when the investment period is outside protocol bounds.
	ErrVaultCreateInvestmentPeriodInvalid = errors.New("vaultCreate: investment period must be at least 180 and less than 946708560 seconds")
	// ErrVaultCreateAssetRequired is returned when Asset is not set on a VaultCreate transaction.
	ErrVaultCreateAssetRequired = errors.New("vaultCreate: Asset is required")
	// ErrVaultCreateAssetsMaximumInvalid is returned when AssetsMaximum is not a valid non-negative XRPL number.
	ErrVaultCreateAssetsMaximumInvalid = errors.New("vaultCreate: AssetsMaximum must be a valid non-negative XRPL number")
	// ErrVaultCreateWithdrawalPolicyInvalid is returned when WithdrawalPolicy is set to an unsupported value.
	ErrVaultCreateWithdrawalPolicyInvalid = fmt.Errorf(
		"vaultCreate: WithdrawalPolicy must be %d (first come, first served)",
		types.VaultStrategyFirstComeFirstServe,
	)
	// ErrVaultCreateDataInvalid is returned when Data is not a valid hex string or exceeds 512 characters (256 bytes).
	ErrVaultCreateDataInvalid = errors.New("vaultCreate: Data must be a valid hex string and at most 512 characters (256 bytes)")
	// ErrVaultCreateMPTokenMetadataInvalid is returned when MPTokenMetadata is not a valid hex string or exceeds 2048 characters (1024 bytes).
	ErrVaultCreateMPTokenMetadataInvalid = errors.New("vaultCreate: MPTokenMetadata must be a valid hex string and at most 2048 characters (1024 bytes)")
	// ErrVaultCreateScaleInvalid is returned when Scale is not between 0 and 18 inclusive.
	ErrVaultCreateScaleInvalid = errors.New("vaultCreate: Scale must be between 0 and 18 inclusive")
	// ErrVaultCreateScaleRequiresIOU is returned when Scale is set for a non-IOU asset.
	ErrVaultCreateScaleRequiresIOU = errors.New("vaultCreate: Scale is only valid for IOU assets")
	// ErrVaultCreateDomainIDRequiresPrivateFlag is returned when DomainID is set without the TfVaultPrivate flag.
	ErrVaultCreateDomainIDRequiresPrivateFlag = errors.New("vaultCreate: DomainID requires the TfVaultPrivate flag to be set")
	// ErrVaultCreateDomainIDInvalid is returned when DomainID is not a valid 64-character hexadecimal string.
	ErrVaultCreateDomainIDInvalid = errors.New("vaultCreate: DomainID must be a valid 64-character hexadecimal string")

	// ErrVaultSetVaultIDRequired is returned when VaultID is not set on a VaultSet transaction.
	ErrVaultSetVaultIDRequired = errors.New("vaultSet: VaultID is required")
	// ErrVaultSetVaultIDInvalid is returned when VaultID is not a valid non-zero 64-character hexadecimal string.
	ErrVaultSetVaultIDInvalid = errors.New("vaultSet: VaultID must be a non-zero 64-character hexadecimal string")
	// ErrVaultSetEmptyUpdate is returned when a VaultSet transaction sets none of DomainID, AssetsMaximum, or Data.
	ErrVaultSetEmptyUpdate = errors.New("vaultSet: at least one of DomainID, AssetsMaximum, or Data must be set")
	// ErrVaultSetAssetsMaximumInvalid is returned when AssetsMaximum is not a valid non-negative XRPL number.
	ErrVaultSetAssetsMaximumInvalid = errors.New("vaultSet: AssetsMaximum must be a valid non-negative XRPL number")
	// ErrVaultSetDataInvalid is returned when Data is not a valid hex string or exceeds 512 characters (256 bytes).
	ErrVaultSetDataInvalid = errors.New("vaultSet: Data must be a valid hex string and at most 512 characters (256 bytes)")
	// ErrVaultSetDomainIDInvalid is returned when DomainID is not a valid 64-character hexadecimal string.
	ErrVaultSetDomainIDInvalid = errors.New("vaultSet: DomainID must be a valid 64-character hexadecimal string")

	// ErrVaultDeleteMemoDataInvalid is returned for empty, malformed, or oversized deletion metadata.
	ErrVaultDeleteMemoDataInvalid = errors.New("vaultDelete: MemoData must encode 1 to 256 complete bytes as hexadecimal")
	// ErrVaultDeleteVaultIDRequired is returned when VaultID is not set on a VaultDelete transaction.
	ErrVaultDeleteVaultIDRequired = errors.New("vaultDelete: VaultID is required")
	// ErrVaultDeleteVaultIDInvalid is returned when VaultID is not a valid 64-character hexadecimal string.
	ErrVaultDeleteVaultIDInvalid = errors.New("vaultDelete: VaultID must be a valid 64-character hexadecimal string")

	// ErrVaultDepositVaultIDRequired is returned when VaultID is not set on a VaultDeposit transaction.
	ErrVaultDepositVaultIDRequired = errors.New("vaultDeposit: VaultID is required")
	// ErrVaultDepositVaultIDInvalid is returned when VaultID is not a valid 64-character hexadecimal string.
	ErrVaultDepositVaultIDInvalid = errors.New("vaultDeposit: VaultID must be a valid 64-character hexadecimal string")
	// ErrVaultDepositAmountRequired is returned when Amount is not set on a VaultDeposit transaction.
	ErrVaultDepositAmountRequired = errors.New("vaultDeposit: Amount is required")

	// ErrVaultWithdrawVaultIDRequired is returned when VaultID is not set on a VaultWithdraw transaction.
	ErrVaultWithdrawVaultIDRequired = errors.New("vaultWithdraw: VaultID is required")
	// ErrVaultWithdrawVaultIDInvalid is returned when VaultID is not a valid 64-character hexadecimal string.
	ErrVaultWithdrawVaultIDInvalid = errors.New("vaultWithdraw: VaultID must be a valid 64-character hexadecimal string")
	// ErrVaultWithdrawAmountRequired is returned when Amount is not set on a VaultWithdraw transaction.
	ErrVaultWithdrawAmountRequired = errors.New("vaultWithdraw: Amount is required")

	// ErrVaultClawbackVaultIDRequired is returned when VaultID is not set on a VaultClawback transaction.
	ErrVaultClawbackVaultIDRequired = errors.New("vaultClawback: VaultID is required")
	// ErrVaultClawbackVaultIDInvalid is returned when VaultID is not a valid 64-character hexadecimal string.
	ErrVaultClawbackVaultIDInvalid = errors.New("vaultClawback: VaultID must be a valid 64-character hexadecimal string")
	// ErrVaultClawbackAmountInvalidType is returned when Amount is XRP on a VaultClawback transaction.
	ErrVaultClawbackAmountInvalidType = errors.New("vaultClawback: Amount must be an IssuedCurrencyAmount or MPTCurrencyAmount")
	// ErrVaultClawbackHolderRequired is returned when Holder is not set on a VaultClawback transaction.
	ErrVaultClawbackHolderRequired = errors.New("vaultClawback: Holder is required")
	// ErrVaultClawbackHolderInvalid is returned when Holder is not a valid XRPL address.
	ErrVaultClawbackHolderInvalid = errors.New("vaultClawback: Holder must be a valid XRPL address")

	// confidential mpt

	// ErrConfidentialMPTInvalidIssuanceID is returned when MPTokenIssuanceID is not an exact 24-byte hexadecimal value.
	ErrConfidentialMPTInvalidIssuanceID = errors.New("confidential MPT: MPTokenIssuanceID must be exactly 48 hex characters")
	// ErrConfidentialMPTInvalidFlags is returned when a confidential MPT transaction sets transaction-specific flags.
	// XLS-96 defines no transaction-specific flags for these transaction types.
	ErrConfidentialMPTInvalidFlags = errors.New("confidential MPT: unsupported transaction flags")
	// ErrConfidentialMPTInvalidAmount is returned when MPTAmount exceeds the protocol maximum.
	ErrConfidentialMPTInvalidAmount = errors.New("confidential MPT: MPTAmount must not exceed 9223372036854775807")
	// ErrConfidentialMPTIssuerNotAllowed is returned when the issuance issuer occupies a holder role.
	// XLS-96 forbids the issuer from holding a confidential balance of its own issuance.
	ErrConfidentialMPTIssuerNotAllowed = errors.New("confidential MPT: account cannot be the issuance issuer")
	// ErrConfidentialMPTIssuerRequired is returned when an issuer-only confidential MPT transaction is submitted by another account.
	ErrConfidentialMPTIssuerRequired = errors.New("confidential MPT: Account must be the issuance issuer")
	// ErrConfidentialClawbackInvalidHolder is returned when the Holder address is invalid on a confidential MPT clawback.
	ErrConfidentialClawbackInvalidHolder = errors.New("confidential MPT clawback: invalid Holder address")
	// ErrConfidentialClawbackSelfClawback is returned when the Holder is the same as the Account on a confidential MPT clawback.
	ErrConfidentialClawbackSelfClawback = errors.New("confidential MPT clawback: Holder cannot be the same as Account")
	// ErrConfidentialClawbackHolderTagNotAllowed is returned when Holder is an X-address with an embedded tag.
	// It wraps ErrAccountIDTagNotAllowed so a caller can match the field or the condition.
	ErrConfidentialClawbackHolderTagNotAllowed = fmt.Errorf("confidential MPT clawback: Holder X-address cannot contain a tag: %w", ErrAccountIDTagNotAllowed)
	// ErrConfidentialClawbackInvalidAmount is returned when MPTAmount is outside the valid non-zero protocol range.
	ErrConfidentialClawbackInvalidAmount = errors.New("confidential MPT clawback: MPTAmount must be between 1 and 9223372036854775807")
	// ErrConfidentialClawbackBadProof is returned when ZKProof does not match the required clawback proof length.
	ErrConfidentialClawbackBadProof = errors.New("confidential MPT clawback: ZKProof must be 128 hex characters (64-byte compact clawback proof)")

	// ErrConfidentialConvertKeyProofMismatch is returned when HolderEncryptionKey and ZKProof are not both present or both absent.
	ErrConfidentialConvertKeyProofMismatch = errors.New("confidential MPT convert: HolderEncryptionKey and ZKProof must both be present or both absent")
	// ErrConfidentialConvertInvalidEncryptionKey is returned when HolderEncryptionKey is not a valid compressed secp256k1 point.
	ErrConfidentialConvertInvalidEncryptionKey = errors.New("confidential MPT convert: HolderEncryptionKey must be a valid 33-byte compressed secp256k1 point")
	// ErrConfidentialConvertInvalidProofLength is returned when ZKProof is not 128 hex characters.
	ErrConfidentialConvertInvalidProofLength = errors.New("confidential MPT convert: ZKProof must be 128 hex characters (64-byte Schnorr PoK)")
	// ErrConfidentialConvertInvalidBlindingFactor is returned when BlindingFactor is not 64 hex characters.
	ErrConfidentialConvertInvalidBlindingFactor = errors.New("confidential MPT convert: BlindingFactor must be 64 hex characters (32 bytes)")
	// ErrConfidentialConvertInvalidCiphertext is returned when a convert ciphertext is not valid.
	ErrConfidentialConvertInvalidCiphertext = errors.New("confidential MPT convert: encrypted amounts must be valid 66-byte ElGamal ciphertexts with two compressed secp256k1 points")
	// ErrConfidentialConvertBackInvalidAmount is returned when MPTAmount is outside the valid non-zero protocol range.
	ErrConfidentialConvertBackInvalidAmount = errors.New("confidential MPT convert back: MPTAmount must be between 1 and 9223372036854775807")
	// ErrConfidentialConvertBackInvalidBlindingFactor is returned when BlindingFactor is not 64 hex characters on a convert back.
	ErrConfidentialConvertBackInvalidBlindingFactor = errors.New("confidential MPT convert back: BlindingFactor must be 64 hex characters (32 bytes)")
	// ErrConfidentialConvertBackInvalidCiphertext is returned when a ciphertext field is not valid on a convert back.
	ErrConfidentialConvertBackInvalidCiphertext = errors.New("confidential MPT convert back: encrypted amounts must be valid 66-byte ElGamal ciphertexts with two compressed secp256k1 points")
	// ErrConfidentialConvertBackInvalidCommitment is returned when BalanceCommitment is not valid on a convert back.
	ErrConfidentialConvertBackInvalidCommitment = errors.New("confidential MPT convert back: BalanceCommitment must be a valid 33-byte compressed secp256k1 point")
	// ErrConfidentialConvertBackInvalidProof is returned when ZKProof does not match the required convert-back proof length.
	ErrConfidentialConvertBackInvalidProof = errors.New("confidential MPT convert back: ZKProof must be 1632 hex characters (816-byte proof bundle)")
	// ErrConfidentialSendInvalidDestination is returned when the Destination address is invalid.
	ErrConfidentialSendInvalidDestination = errors.New("confidential MPT send: invalid Destination address")
	// ErrConfidentialSendSelfSend is returned when Destination is the same as Account.
	ErrConfidentialSendSelfSend = errors.New("confidential MPT send: Destination cannot be the same as Account")
	// ErrConfidentialSendDestinationIsIssuer is returned when Destination is the issuance issuer.
	// XLS-96 forbids the issuer from holding a confidential balance of its own issuance.
	ErrConfidentialSendDestinationIsIssuer = errors.New("confidential MPT send: Destination cannot be the issuance issuer")
	// ErrConfidentialSendInvalidCiphertext is returned when a send ciphertext is not valid.
	ErrConfidentialSendInvalidCiphertext = errors.New("confidential MPT send: encrypted amounts must be valid 66-byte ElGamal ciphertexts with two compressed secp256k1 points")
	// ErrConfidentialSendInvalidCommitment is returned when a send commitment is not valid.
	ErrConfidentialSendInvalidCommitment = errors.New("confidential MPT send: commitments must be valid 33-byte compressed secp256k1 points")
	// ErrConfidentialSendInvalidProof is returned when ZKProof does not match the required send proof length.
	ErrConfidentialSendInvalidProof = errors.New("confidential MPT send: ZKProof must be 1892 hex characters (946-byte proof bundle)")

	// NFT utilities

	// ErrInvalidNFTokenMintMeta is returned when metadata passed to GetNFTokenID or GetNFTokenIDFromBlob is nil, invalid, or lacks required fields such as AffectedNodes or TransactionResult.
	ErrInvalidNFTokenMintMeta = errors.New("nftoken: metadata must contain AffectedNodes and TransactionResult from an NFTokenMint transaction")
	// ErrNFTokenIDNotFound is returned when no newly minted NFTokenID is found in transaction metadata.
	ErrNFTokenIDNotFound = errors.New("nftoken: minted NFTokenID not found in transaction metadata")

	// pseudo-transactions

	// ErrPseudoTransactionNonZeroAccount is returned when a pseudo-transaction Account is not the canonical classic ACCOUNT_ZERO address (or empty for UNLModify).
	// It wraps ErrInvalidAccount so callers can match either the field or the condition.
	ErrPseudoTransactionNonZeroAccount = fmt.Errorf("%w: pseudo-transaction Account must be ACCOUNT_ZERO", ErrInvalidAccount)
	// ErrPseudoTransactionNonZeroFee is returned when a pseudo-transaction has a non-zero Fee.
	ErrPseudoTransactionNonZeroFee = errors.New("pseudo-transaction Fee must be 0")
	// ErrPseudoTransactionNonZeroSequence is returned when a pseudo-transaction has a non-zero Sequence.
	ErrPseudoTransactionNonZeroSequence = errors.New("pseudo-transaction Sequence must be 0")
	// ErrPseudoTransactionPreviousTxnID is returned when a pseudo-transaction carries PreviousTxnID.
	// It wraps ErrPseudoTransactionNonZeroSequence, matching xrpld's Change::preflight temBAD_SEQUENCE.
	ErrPseudoTransactionPreviousTxnID = fmt.Errorf("%w: pseudo-transaction must not carry PreviousTxnID", ErrPseudoTransactionNonZeroSequence)
	// ErrPseudoTransactionSigned is returned when a pseudo-transaction carries SigningPubKey, TxnSignature, or Signers.
	ErrPseudoTransactionSigned = errors.New("pseudo-transaction must not carry signing fields")
	// ErrInvalidAmendment is returned when Amendment is not a valid 64-character hexadecimal string.
	ErrInvalidAmendment = errors.New("invalid Amendment, must be a valid 64-character hexadecimal string")
	// ErrMissingLedgerSequence is returned when a required LedgerSequence field is zero.
	ErrMissingLedgerSequence = errors.New("missing required field: LedgerSequence")
	// ErrSetFeeLegacyFields is returned when a SetFee transaction includes retired pre-XRPFees fields.
	ErrSetFeeLegacyFields = errors.New("set fee: legacy pre-XRPFees fields (BaseFee, ReferenceFeeUnits, ReserveBase, ReserveIncrement) are not allowed")
	// ErrSetFeeMissingFields is returned when a SetFee transaction lacks any required XRPFees drops field.
	ErrSetFeeMissingFields = errors.New("set fee: must set all XRPFees drops fields (BaseFeeDrops, ReserveBaseDrops, ReserveIncrementDrops)")
	// ErrSetFeeMissingSmartEscrowFields is returned when a SetFee transaction sets only a subset of the SmartEscrow fee fields (GasLimit, BytecodeSizeLimit, GasPrice).
	ErrSetFeeMissingSmartEscrowFields = errors.New("set fee: SmartEscrow fee fields (GasLimit, BytecodeSizeLimit, GasPrice) must either all be set or all be omitted")
	// ErrSetFeeInvalidGasLimit is returned when GasLimit exceeds the protocol maximum (2000000).
	ErrSetFeeInvalidGasLimit = errors.New("set fee: GasLimit exceeds maximum allowed (2000000)")
	// ErrSetFeeInvalidBytecodeSizeLimit is returned when BytecodeSizeLimit exceeds the protocol maximum (200000).
	ErrSetFeeInvalidBytecodeSizeLimit = errors.New("set fee: BytecodeSizeLimit exceeds maximum allowed (200000)")
	// ErrSetFeeInvalidGasPrice is returned when GasPrice is below the protocol minimum (1).
	ErrSetFeeInvalidGasPrice = errors.New("set fee: GasPrice must be at least 1")
	// ErrSetFeeDropsExceedsMax is returned when a SetFee drops field exceeds the native XRP limit.
	ErrSetFeeDropsExceedsMax = errors.New("set fee: drops field exceeds the native XRP limit")
	// ErrInvalidUNLModifyDisabling is returned when UNLModifyDisabling is missing or neither 0 nor 1.
	ErrInvalidUNLModifyDisabling = errors.New("unl modify: UNLModifyDisabling must be 0 or 1")
	// ErrInvalidUNLModifyValidator is returned when UNLModifyValidator is not a valid 33-byte hex-encoded public key (02, 03, or ED prefix).
	// It wraps ErrInvalidHexPublicKey so callers can match either the field or the shared key format condition.
	ErrInvalidUNLModifyValidator = fmt.Errorf("unl modify: UNLModifyValidator: %w", ErrInvalidHexPublicKey)
)

// ErrAMMTradingFeeTooHigh is returned when the AMM trading fee exceeds the maximum allowed.
type ErrAMMTradingFeeTooHigh struct {
	Value uint16
	Limit uint64
}

// Error implements the error interface for ErrAMMTradingFeeToHigh
func (e ErrAMMTradingFeeTooHigh) Error() string {
	return fmt.Sprintf("AMM trading fee exceeds maximum allowed: got %d, must be less or equal than %d", e.Value, e.Limit)
}

// ErrOraclePriceDataSeriesItems is returned when the number of PriceDataSeries items exceeds the maximum allowed.
type ErrOraclePriceDataSeriesItems struct {
	Length int
	Limit  int
}

// Error implements the error interface for ErrOraclePriceDataSeriesItems.
func (e ErrOraclePriceDataSeriesItems) Error() string {
	return fmt.Sprintf("oracle price data series items exceed maximum allowed: ot %d, max %d", e.Length, e.Limit)
}

// ErrTicketCreateInvalidTicketCount is returned when the ticket count is outside the valid range.
type ErrTicketCreateInvalidTicketCount struct {
	TicketCount    uint32
	MinTicketCount uint32
	MaxTicketCount uint32
}

// Error implements the error interface for ErrTicketCreateInvalidTicketCount.
func (e ErrTicketCreateInvalidTicketCount) Error() string {
	return fmt.Sprintf("invalid ticket count %d: must be between %d and %d", e.TicketCount, e.MinTicketCount, e.MaxTicketCount)
}

// ErrTransactionInvalidField is returned when a field has an invalid value.
type ErrTransactionInvalidField struct {
	Type  string
	Field string
}

// Error implements the error interface for ErrTransactionInvalidField
func (e ErrTransactionInvalidField) Error() string {
	return fmt.Sprintf("%s invalid field: %s", e.Type, e.Field)
}

// ErrMissingField is returned when a required field is missing.
type ErrMissingField struct {
	Field string
}

// Error implements the error interface for ErrMissingField
func (e ErrMissingField) Error() string {
	return fmt.Sprintf("missing field required: %s", e.Field)
}
