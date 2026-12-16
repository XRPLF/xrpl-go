package client

import (
	"errors"

	binarycodectypes "github.com/XRPLF/xrpl-go/binary-codec/types"
)

var (
	// errDecodeTransactionBlob prefixes a panic recovered while decoding a transaction blob.
	// It stays unexported: callers match the wrapped panic value, not this stage prefix.
	errDecodeTransactionBlob = errors.New("decode transaction blob")

	// address

	// ErrAddressFieldIsNotAString indicates that an address-bearing transaction
	// field has the wrong Go type.
	ErrAddressFieldIsNotAString = errors.New("transaction address field must be a string")
	// ErrTagFieldIsNotAUint32 indicates that an explicit source or destination
	// tag has the wrong Go type.
	ErrTagFieldIsNotAUint32 = errors.New("transaction tag field must be a uint32")
	// ErrInvalidAddress indicates that an in-scope transaction address is neither
	// a valid classic address nor a valid X-address.
	ErrInvalidAddress = errors.New("invalid transaction address")
	// ErrMismatchedTag indicates that an explicit transaction tag conflicts with
	// the tag embedded in an X-address.
	ErrMismatchedTag = errors.New("transaction tag mismatch")
	// ErrAccountIDTagNotAllowed indicates that a tagless AccountID field received
	// an X-address with an embedded tag.
	ErrAccountIDTagNotAllowed = binarycodectypes.ErrAccountIDTagNotAllowed

	// account

	// ErrCannotFundWalletWithoutClassicAddress is returned when attempting to fund a wallet without a classic address.
	ErrCannotFundWalletWithoutClassicAddress = errors.New("cannot fund wallet without a classic address")
	// ErrFundWalletBalanceNotUpdated is returned when the wallet balance does not update on the validated ledger after polling.
	ErrFundWalletBalanceNotUpdated = errors.New("fund wallet: balance did not update on validated ledger after polling")
	// ErrFaucetProviderRequired is returned when FundWalletWithOptions has neither a faucet provider, a faucet host, nor a known faucet network ID.
	ErrFaucetProviderRequired = errors.New("faucet provider or faucet host is required")
	// ErrUnsupportedFaucetOptions is returned when FundWalletWithOptions receives custom faucet options
	// while using a legacy FaucetProvider that does not implement FaucetProviderWithOptions.
	ErrUnsupportedFaucetOptions = errors.New("configured faucet provider does not support custom funding options")

	// ErrAccountCannotBeDeleted is returned when associated objects prevent account deletion.
	ErrAccountCannotBeDeleted = errors.New("account cannot be deleted; there are Escrows, PayChannels, RippleStates, or Checks associated with the account")
	// ErrAccountHasSponsorshipObligations is returned when SponsoringOwnerCount or SponsoringAccountCount is present.
	ErrAccountHasSponsorshipObligations = errors.New("account cannot be deleted: outstanding sponsorship obligations (SponsoringOwnerCount/SponsoringAccountCount)")
	// ErrAccountDeleteSponsorMismatch is returned when the account's Sponsor does not match the supplied AccountDelete Destination.
	ErrAccountDeleteSponsorMismatch = errors.New("account cannot be deleted: Sponsor does not match the AccountDelete Destination")

	// pagination and query sugar

	// ErrNoNextPage is returned by RequestNextPage when a response has no pagination marker.
	ErrNoNextPage = errors.New("response does not have a next page")
	// ErrPaginationLoop is returned by RequestAll when the server returns a repeated pagination marker.
	ErrPaginationLoop = errors.New("pagination stopped: server returned a repeated marker")
	// ErrInvalidMarker is returned by RequestAll when a pagination marker cannot be canonicalized as JSON.
	ErrInvalidMarker = errors.New("pagination stopped: invalid marker")
	// ErrInvalidMaxPages is returned when RequestAllOptions.MaxPages is negative.
	ErrInvalidMaxPages = errors.New("max pages must not be negative")
	// ErrMaxPagesExceeded is returned when RequestAll reaches MaxPages while more pages remain.
	ErrMaxPagesExceeded = errors.New("pagination exceeded maximum page limit")
	// ErrInvalidLimit is returned when a query helper receives a negative limit.
	ErrInvalidLimit = errors.New("limit must not be negative")

	// network

	// ErrNetworkIDUnavailable indicates that a client cannot safely determine
	// the server's network identity.
	ErrNetworkIDUnavailable = errors.New("server network ID is unavailable")
	// ErrBuildVersionUnavailable indicates that a restricted network's rippled
	// version is unavailable, so NetworkID requiredness cannot be determined.
	ErrBuildVersionUnavailable = errors.New("server build version is unavailable")
	// ErrInvalidBuildVersion indicates that a restricted network returned a
	// build version that cannot be compared with rippled 1.11.0.
	ErrInvalidBuildVersion = errors.New("invalid server build version")
	// errInvalidRippledVersionFormat indicates that a rippled version does not
	// contain its required major, minor, and patch components.
	errInvalidRippledVersionFormat = errors.New("version must have major, minor, and patch components")
	// ErrNetworkIDOverrideMismatch indicates that a client override does not
	// match the identity discovered from server_info.
	ErrNetworkIDOverrideMismatch = errors.New("configured network ID does not match server network ID")
	// ErrNetworkIDFieldIsNotAUint32 indicates that a transaction NetworkID value
	// has the wrong Go type.
	ErrNetworkIDFieldIsNotAUint32 = errors.New("field NetworkID must be a uint32")
	// ErrNetworkIDFieldMismatch indicates that a transaction NetworkID value
	// does not match the client identity.
	ErrNetworkIDFieldMismatch = errors.New("field NetworkID must match expected NetworkID")
	// ErrNetworkIDFieldUnexpected indicates that NetworkID was supplied on a
	// network or rippled version where the field must be omitted.
	ErrNetworkIDFieldUnexpected = errors.New("field NetworkID must be omitted for this network")

	// batch

	// ErrRawTransactionsFieldIsNotAnArray indicates a malformed Batch wrapper.
	ErrRawTransactionsFieldIsNotAnArray = errors.New("field RawTransactions must be an array")
	// ErrRawTransactionFieldIsNotAnObject indicates a malformed inner Batch wrapper.
	ErrRawTransactionFieldIsNotAnObject = errors.New("field RawTransaction must be an object")
	// ErrBatchRawTransactionsCount indicates that a Batch has fewer than two or more than eight inner transactions.
	ErrBatchRawTransactionsCount = errors.New("batch RawTransactions must contain between 2 and 8 transactions")
	// ErrSigningPubKeyFieldMustBeEmpty indicates that an inner Batch SigningPubKey is not an empty string.
	ErrSigningPubKeyFieldMustBeEmpty = errors.New("field SigningPubKey must be empty")
	// ErrTxnSignatureFieldMustBeEmpty indicates that an inner Batch contains a forbidden TxnSignature field.
	ErrTxnSignatureFieldMustBeEmpty = errors.New("field TxnSignature must be empty")
	// ErrSignersFieldMustBeEmpty indicates that an inner Batch contains a forbidden Signers field.
	ErrSignersFieldMustBeEmpty = errors.New("field Signers must be empty")
	// ErrAccountFieldIsNotAString indicates that an inner Batch Account field is not a string.
	ErrAccountFieldIsNotAString = errors.New("field Account must be a string")

	// transaction

	// ErrMissingTxSignatureOrSigningPubKey is returned when a transaction has no complete signing form.
	ErrMissingTxSignatureOrSigningPubKey = errors.New("transaction must include a complete TxnSignature/SigningPubKey or Signers form")
	// ErrNilTransaction is returned when a nil transaction is submitted or autofilled.
	ErrNilTransaction = errors.New("transaction must not be nil")
	// ErrInvalidRequestPayload is returned when a request is nil or does not encode as a JSON object.
	ErrInvalidRequestPayload = errors.New("request must encode as a JSON object")
	// ErrMissingLastLedgerSequenceInTransaction is returned when a reliable-submission transaction does not contain LastLedgerSequence.
	ErrMissingLastLedgerSequenceInTransaction = errors.New("missing LastLedgerSequence in transaction")
	// ErrMissingWallet is returned when a wallet is required but not provided for an unsigned transaction.
	ErrMissingWallet = errors.New("wallet must be provided when submitting an unsigned transaction")
	// ErrMissingAccountInTransaction is returned when the Account field is missing from a transaction.
	ErrMissingAccountInTransaction = errors.New("missing Account in transaction")
	// ErrInvalidFulfillmentLength is returned when the fulfillment length is invalid.
	ErrInvalidFulfillmentLength = errors.New("invalid fulfillment length")
	// ErrInvalidSignedTransaction indicates that transaction signing fields do not
	// form a complete single-sign, multisign, or permitted inner-Batch structure.
	ErrInvalidSignedTransaction = errors.New("transaction has an invalid signed form")
	// ErrLoanSetMissingCounterpartySignature indicates that a standalone LoanSet
	// transaction is missing or has a structurally incomplete CounterpartySignature.
	ErrLoanSetMissingCounterpartySignature = errors.New("LoanSet requires a structurally complete CounterpartySignature; remove any empty or partial CounterpartySignature placeholder and use wallet.SignLoanSetByCounterparty before submitting")
	// ErrTransactionNotMultisigned indicates that SubmitMultisigned received a transaction in another signing form.
	ErrTransactionNotMultisigned = errors.New("transaction is not multisigned")
	// ErrPseudoTransactionNotSubmittable is returned when attempting to submit a
	// consensus-generated pseudo-transaction (EnableAmendment, SetFee, or UNLModify).
	ErrPseudoTransactionNotSubmittable = errors.New("pseudo-transactions cannot be submitted")
	// ErrAmountAndDeliverMaxMustBeIdentical indicates that a Payment has conflicting Amount and DeliverMax values.
	ErrAmountAndDeliverMaxMustBeIdentical = errors.New("payment transaction: Amount and DeliverMax fields must be identical when both are provided")

	// ErrTransactionNotSponsored indicates that a sponsorship preflight received a transaction
	// without the Sponsor and SponsorFlags common fields.
	ErrTransactionNotSponsored = errors.New("transaction is not sponsored: Sponsor and SponsorFlags are required")
	// ErrSponsorshipFeeUnavailable indicates that a sponsorship preflight has neither an estimated
	// fee nor a transaction Fee to validate.
	ErrSponsorshipFeeUnavailable = errors.New("sponsorship fee is unavailable: supply an estimated fee or set the transaction Fee")
	// ErrSponsorshipFeeIsNotAString indicates that a transaction Fee value has the wrong Go type.
	ErrSponsorshipFeeIsNotAString = errors.New("field Fee must be a string")
	// ErrInvalidSponsorshipFee indicates that a sponsorship preflight fee is not a whole, non-
	// negative number of drops.
	ErrInvalidSponsorshipFee = errors.New("invalid sponsorship fee")
	// ErrSponsorshipEntryUnexpectedType indicates that a ledger_entry lookup returned a node that
	// is not a Sponsorship entry.
	ErrSponsorshipEntryUnexpectedType = errors.New("ledger entry is not a Sponsorship entry")
	// ErrSponsorshipEntryMalformed indicates that a Sponsorship ledger entry could not be decoded.
	ErrSponsorshipEntryMalformed = errors.New("malformed Sponsorship ledger entry")
	// ErrSponsorshipEntryMismatch indicates that a ledger_entry lookup returned a Sponsorship entry
	// whose Owner or Sponsee differs from the requested sponsor and sponsee.
	ErrSponsorshipEntryMismatch = errors.New("sponsorship ledger entry does not match the requested sponsor and sponsee")
	// ErrSponsorshipEntryNotFound indicates that no Sponsorship ledger entry exists for the
	// sponsor and sponsee, and the transaction carries no sponsor co-signature to authorize the
	// sponsorship instead.
	ErrSponsorshipEntryNotFound = errors.New("no Sponsorship ledger entry and no SponsorSignature")
	// ErrSponsorshipFeeSignatureRequired indicates that the Sponsorship entry sets
	// lsfSponsorshipRequireSignForFee, so fee sponsorship needs a sponsor co-signature.
	ErrSponsorshipFeeSignatureRequired = errors.New("fee sponsorship requires a SponsorSignature")
	// ErrSponsorshipReserveSignatureRequired indicates that the Sponsorship entry sets
	// lsfSponsorshipRequireSignForReserve, so reserve sponsorship needs a sponsor co-signature.
	ErrSponsorshipReserveSignatureRequired = errors.New("reserve sponsorship requires a SponsorSignature")
	// ErrSponsorshipFeeAmountMissing indicates that the Sponsorship entry has no FeeAmount to draw
	// a sponsored fee from.
	ErrSponsorshipFeeAmountMissing = errors.New("sponsorship has no FeeAmount for fee sponsorship")
	// ErrSponsorshipFeeBudgetExhausted indicates that the Sponsorship entry's FeeAmount cannot
	// cover the transaction fee.
	ErrSponsorshipFeeBudgetExhausted = errors.New("sponsorship FeeAmount cannot cover the transaction fee")
	// ErrSponsorshipMaxFeeExceeded indicates that the transaction fee is above the Sponsorship
	// entry's per-transaction MaxFee cap.
	ErrSponsorshipMaxFeeExceeded = errors.New("transaction fee exceeds the sponsorship MaxFee")

	// fee

	// ErrFeeFieldMissing is retained for the deprecated fee calculation error.
	ErrFeeFieldMissing = errors.New("fee field missing after calculation")
	// ErrCounterpartyRequired is retained for the deprecated counterparty error.
	ErrCounterpartyRequired = errors.New("field Counterparty is required")

	// ErrInvalidFeeValue is returned when a fee input is not a finite,
	// non-negative decimal value.
	ErrInvalidFeeValue = errors.New("invalid fee value")
	// ErrFeeHasTooManyDecimals is returned when an XRP fee cannot be represented
	// as a whole number of drops.
	ErrFeeHasTooManyDecimals = errors.New("fee has more than six decimal places")
	// ErrCouldNotGetBaseFeeXrp is returned when BaseFeeXrp cannot be retrieved
	// from ServerInfo.
	ErrCouldNotGetBaseFeeXrp = errors.New("get fee xrp: could not get BaseFeeXrp from ServerInfo")
	// ErrCouldNotFetchOwnerReserve is returned when the owner reserve fee cannot
	// be fetched.
	ErrCouldNotFetchOwnerReserve = errors.New("could not fetch Owner Reserve")
	// ErrLoanBrokerIDRequired is returned when LoanBrokerID is required but not
	// provided.
	ErrLoanBrokerIDRequired = errors.New("LoanBrokerID is required for LoanSet transaction")
	// ErrCouldNotFetchLoanBroker is returned when the LoanBroker cannot be fetched.
	ErrCouldNotFetchLoanBroker = errors.New("could not fetch LoanBroker")
	// ErrCouldNotFetchLoanBrokerOwner is returned when the Owner field cannot be
	// extracted from LoanBroker.
	ErrCouldNotFetchLoanBrokerOwner = errors.New("could not fetch LoanBroker Owner")
	// ErrRawTransactionsFieldMissing is returned when a Batch has no
	// RawTransactions field.
	ErrRawTransactionsFieldMissing = errors.New("RawTransactions field missing from Batch transaction")
	// ErrRawTransactionFieldMissing is returned when a Batch wrapper has no
	// RawTransaction field.
	ErrRawTransactionFieldMissing = errors.New("RawTransaction field missing from wrapper")
	// ErrPreliminaryResult indicates that reliable submission stopped on a
	// malformed preliminary engine result.
	ErrPreliminaryResult = errors.New("malformed preliminary transaction result")
	// ErrTransactionExpired indicates that the validated ledger passed the
	// transaction's LastLedgerSequence without a validated transaction result.
	ErrTransactionExpired = errors.New("transaction expired before validation")
	// ErrFinalityTransport indicates that repeated transport or response failures
	// prevented reliable-submission monitoring from making progress.
	ErrFinalityTransport = errors.New("transaction finality monitoring transport failure")
	// ErrInvalidPollInterval indicates that a reliable-submission poll interval is negative.
	ErrInvalidPollInterval = errors.New("transaction finality poll interval must not be negative")
	// ErrInvalidMaxRetries indicates that a reliable-submission retry limit is not positive.
	ErrInvalidMaxRetries = errors.New("transaction finality max retries must be positive")
	// ErrInvalidLastLedgerSequence indicates a zero reliable-submission ledger boundary.
	ErrInvalidLastLedgerSequence = errors.New("transaction finality LastLedgerSequence must be positive")
	// ErrInvalidValidatedLedgerResponse indicates that a validated-ledger query
	// returned a response that was not validated or did not identify a ledger.
	ErrInvalidValidatedLedgerResponse = errors.New("invalid validated ledger response")

	errNilValidatedTransactionResponse = errors.New("validated transaction response is nil")
)
