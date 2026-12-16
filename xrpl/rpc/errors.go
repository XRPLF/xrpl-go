package rpc

import (
	"errors"
	"fmt"

	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
)

const (
	// txnNotFound is the error message returned by the xrpl node when requesting for a not found transaction.
	txnNotFound = "txnNotFound"
	// actNotFound is the error message returned by the xrpl node when requesting for a not found account.
	actNotFound = "actNotFound"
	// entryNotFound is the error message returned by the xrpl node when requesting a ledger entry
	// that does not exist.
	entryNotFound = "entryNotFound"
)

var (
	// transaction

	// ErrMissingTxSignatureOrSigningPubKey is returned when a transaction has no complete signing form.
	ErrMissingTxSignatureOrSigningPubKey = clientinternal.ErrMissingTxSignatureOrSigningPubKey
	// ErrInvalidSignedTransaction is returned when signing fields are malformed, incomplete, empty, or mixed.
	ErrInvalidSignedTransaction = clientinternal.ErrInvalidSignedTransaction
	// ErrLoanSetMissingCounterpartySignature is returned when a standalone LoanSet is submitted with a missing or structurally incomplete CounterpartySignature.
	ErrLoanSetMissingCounterpartySignature = clientinternal.ErrLoanSetMissingCounterpartySignature
	// ErrNilTransaction is returned when a nil transaction is submitted or autofilled.
	ErrNilTransaction = clientinternal.ErrNilTransaction
	// ErrInvalidRequestPayload is returned when a request is nil or does not encode as a JSON object.
	ErrInvalidRequestPayload = clientinternal.ErrInvalidRequestPayload
	// ErrTransactionNotMultisigned is returned when SubmitMultisigned receives a transaction in another signing form.
	ErrTransactionNotMultisigned = clientinternal.ErrTransactionNotMultisigned
	// ErrPseudoTransactionNotSubmittable is returned when attempting to submit a consensus-generated pseudo-transaction.
	ErrPseudoTransactionNotSubmittable = clientinternal.ErrPseudoTransactionNotSubmittable
	// ErrSignerDataIsEmpty is a compatibility alias for ErrTransactionNotMultisigned.
	//
	// Deprecated: Use ErrTransactionNotMultisigned.
	ErrSignerDataIsEmpty = ErrTransactionNotMultisigned
	// ErrMissingLastLedgerSequenceInTransaction is returned when a reliable-submission transaction does not contain LastLedgerSequence.
	ErrMissingLastLedgerSequenceInTransaction = clientinternal.ErrMissingLastLedgerSequenceInTransaction
	// ErrMissingWallet is returned when a wallet is required but not provided for an unsigned transaction.
	ErrMissingWallet = clientinternal.ErrMissingWallet
	// ErrMissingAccountInTransaction is returned when the Account field is missing from a transaction.
	ErrMissingAccountInTransaction = clientinternal.ErrMissingAccountInTransaction
	// ErrPreliminaryResult indicates a malformed preliminary submit result.
	ErrPreliminaryResult = clientinternal.ErrPreliminaryResult
	// ErrTransactionExpired indicates ledger-driven expiry after LastLedgerSequence.
	ErrTransactionExpired = clientinternal.ErrTransactionExpired
	// ErrFinalityTransport indicates repeated transport failures during monitoring.
	ErrFinalityTransport = clientinternal.ErrFinalityTransport
	// ErrInvalidPollInterval indicates a negative reliable-submission poll interval.
	ErrInvalidPollInterval = clientinternal.ErrInvalidPollInterval
	// ErrInvalidMaxRetries indicates a non-positive reliable-submission retry limit.
	ErrInvalidMaxRetries = clientinternal.ErrInvalidMaxRetries
	// ErrInvalidLastLedgerSequence indicates a zero reliable-submission ledger boundary.
	ErrInvalidLastLedgerSequence = clientinternal.ErrInvalidLastLedgerSequence
	// ErrInvalidFulfillmentLength is returned when the fulfillment length is invalid.
	ErrInvalidFulfillmentLength = clientinternal.ErrInvalidFulfillmentLength

	// ErrTransactionNotSponsored is returned when a sponsorship preflight receives a transaction
	// without Sponsor and SponsorFlags.
	ErrTransactionNotSponsored = clientinternal.ErrTransactionNotSponsored
	// ErrSponsorshipFeeUnavailable is returned when a sponsorship preflight has no estimated fee
	// and no transaction Fee.
	ErrSponsorshipFeeUnavailable = clientinternal.ErrSponsorshipFeeUnavailable
	// ErrSponsorshipFeeIsNotAString is returned when the Fee field is not a string.
	ErrSponsorshipFeeIsNotAString = clientinternal.ErrSponsorshipFeeIsNotAString
	// ErrInvalidSponsorshipFee is returned when a sponsorship preflight fee is not a whole, non-
	// negative number of drops.
	ErrInvalidSponsorshipFee = clientinternal.ErrInvalidSponsorshipFee
	// ErrSponsorshipEntryUnexpectedType is returned when a ledger_entry lookup returns a node that
	// is not a Sponsorship entry.
	ErrSponsorshipEntryUnexpectedType = clientinternal.ErrSponsorshipEntryUnexpectedType
	// ErrSponsorshipEntryMalformed is returned when a Sponsorship ledger entry cannot be decoded.
	ErrSponsorshipEntryMalformed = clientinternal.ErrSponsorshipEntryMalformed
	// ErrSponsorshipEntryMismatch is returned when a ledger_entry lookup returns a Sponsorship entry
	// for a different sponsor or sponsee than requested.
	ErrSponsorshipEntryMismatch = clientinternal.ErrSponsorshipEntryMismatch
	// ErrSponsorshipEntryNotFound is returned when no Sponsorship entry exists and the transaction
	// has no SponsorSignature.
	ErrSponsorshipEntryNotFound = clientinternal.ErrSponsorshipEntryNotFound
	// ErrSponsorshipFeeSignatureRequired is returned when the Sponsorship entry requires a
	// signature for fee sponsorship.
	ErrSponsorshipFeeSignatureRequired = clientinternal.ErrSponsorshipFeeSignatureRequired
	// ErrSponsorshipReserveSignatureRequired is returned when the Sponsorship entry requires a
	// signature for reserve sponsorship.
	ErrSponsorshipReserveSignatureRequired = clientinternal.ErrSponsorshipReserveSignatureRequired
	// ErrSponsorshipFeeAmountMissing is returned when the Sponsorship entry has no FeeAmount for
	// fee sponsorship.
	ErrSponsorshipFeeAmountMissing = clientinternal.ErrSponsorshipFeeAmountMissing
	// ErrSponsorshipFeeBudgetExhausted is returned when the Sponsorship entry FeeAmount cannot
	// cover the transaction fee.
	ErrSponsorshipFeeBudgetExhausted = clientinternal.ErrSponsorshipFeeBudgetExhausted
	// ErrSponsorshipMaxFeeExceeded is returned when the transaction fee exceeds the Sponsorship
	// entry MaxFee cap.
	ErrSponsorshipMaxFeeExceeded = clientinternal.ErrSponsorshipMaxFeeExceeded

	// fields

	// ErrAddressFieldIsNotAString is returned when an address field has the wrong Go type.
	ErrAddressFieldIsNotAString = clientinternal.ErrAddressFieldIsNotAString
	// ErrTagFieldIsNotAUint32 is returned when an explicit transaction tag has the wrong Go type.
	ErrTagFieldIsNotAUint32 = clientinternal.ErrTagFieldIsNotAUint32
	// ErrInvalidAddress is returned when an autofilled address is neither classic nor an X-address.
	ErrInvalidAddress = clientinternal.ErrInvalidAddress
	// ErrMismatchedTag is returned when an explicit transaction tag conflicts with an X-address tag.
	ErrMismatchedTag = clientinternal.ErrMismatchedTag
	// ErrAccountIDTagNotAllowed is returned when a tagless AccountID field receives a tagged X-address.
	ErrAccountIDTagNotAllowed = clientinternal.ErrAccountIDTagNotAllowed

	// ErrRawTransactionsFieldIsNotAnArray is returned when the RawTransactions field is not an array type.
	ErrRawTransactionsFieldIsNotAnArray = clientinternal.ErrRawTransactionsFieldIsNotAnArray
	// ErrRawTransactionFieldIsNotAnObject is returned when the RawTransaction field is not an object type.
	ErrRawTransactionFieldIsNotAnObject = clientinternal.ErrRawTransactionFieldIsNotAnObject
	// ErrBatchRawTransactionsCount is returned when a Batch does not contain 2 through 8 inner transactions.
	ErrBatchRawTransactionsCount = clientinternal.ErrBatchRawTransactionsCount
	// ErrSigningPubKeyFieldMustBeEmpty is returned when the SigningPubKey field should be empty but isn't.
	ErrSigningPubKeyFieldMustBeEmpty = clientinternal.ErrSigningPubKeyFieldMustBeEmpty
	// ErrTxnSignatureFieldMustBeEmpty is returned when the TxnSignature field should be absent but isn't.
	ErrTxnSignatureFieldMustBeEmpty = clientinternal.ErrTxnSignatureFieldMustBeEmpty
	// ErrSignersFieldMustBeEmpty is returned when the Signers field should be absent but isn't.
	ErrSignersFieldMustBeEmpty = clientinternal.ErrSignersFieldMustBeEmpty
	// ErrAccountFieldIsNotAString is returned when the Account field is not a string type.
	ErrAccountFieldIsNotAString = clientinternal.ErrAccountFieldIsNotAString
	// ErrNetworkIDFieldIsNotAUint32 is returned when the NetworkID field is set but not a uint32.
	ErrNetworkIDFieldIsNotAUint32 = clientinternal.ErrNetworkIDFieldIsNotAUint32
	// ErrNetworkIDFieldMismatch is returned when the NetworkID field does not match the expected NetworkID.
	ErrNetworkIDFieldMismatch = clientinternal.ErrNetworkIDFieldMismatch
	// ErrNetworkIDFieldUnexpected is returned when NetworkID must be omitted for the target network.
	ErrNetworkIDFieldUnexpected = clientinternal.ErrNetworkIDFieldUnexpected
	// ErrNetworkIDUnavailable is returned when server identity discovery did not produce a network ID.
	ErrNetworkIDUnavailable = clientinternal.ErrNetworkIDUnavailable
	// ErrBuildVersionUnavailable is returned when restricted-network policy cannot be determined without a build version.
	ErrBuildVersionUnavailable = clientinternal.ErrBuildVersionUnavailable
	// ErrInvalidBuildVersion is returned when the discovered rippled version cannot be compared.
	ErrInvalidBuildVersion = clientinternal.ErrInvalidBuildVersion
	// ErrNetworkIDOverrideMismatch is returned when an override differs from server_info.
	ErrNetworkIDOverrideMismatch = clientinternal.ErrNetworkIDOverrideMismatch
	// ErrRawTransactionsFieldMissing is returned when the RawTransactions field is missing from a Batch transaction.
	ErrRawTransactionsFieldMissing = clientinternal.ErrRawTransactionsFieldMissing
	// ErrRawTransactionFieldMissing is returned when the RawTransaction field is missing from a wrapper.
	ErrRawTransactionFieldMissing = clientinternal.ErrRawTransactionFieldMissing
	// ErrFeeFieldMissing was returned when the fee field was missing after calculation.
	//
	// Deprecated: fee calculation no longer returns this error. It will be removed in a future version.
	ErrFeeFieldMissing = clientinternal.ErrFeeFieldMissing

	// wallet

	// ErrCannotFundWalletWithoutClassicAddress is returned when attempting to fund a wallet without a classic address.
	ErrCannotFundWalletWithoutClassicAddress = clientinternal.ErrCannotFundWalletWithoutClassicAddress
	// ErrFundWalletBalanceNotUpdated is returned when the wallet balance does not update on the validated ledger after polling.
	ErrFundWalletBalanceNotUpdated = clientinternal.ErrFundWalletBalanceNotUpdated
	// ErrFaucetProviderRequired is returned when FundWalletWithOptions has neither a faucet provider, a faucet host, nor a known faucet network ID.
	ErrFaucetProviderRequired = clientinternal.ErrFaucetProviderRequired
	// ErrUnsupportedFaucetOptions is returned when FundWalletWithOptions receives custom faucet options
	// while using a legacy FaucetProvider that does not implement FaucetProviderWithOptions.
	ErrUnsupportedFaucetOptions = clientinternal.ErrUnsupportedFaucetOptions

	// pagination and query sugar

	// ErrNoNextPage is returned by RequestNextPage when a response has no pagination marker.
	ErrNoNextPage = clientinternal.ErrNoNextPage
	// ErrPaginationLoop is returned by RequestAll when the server returns a repeated pagination marker.
	ErrPaginationLoop = clientinternal.ErrPaginationLoop
	// ErrInvalidMarker is returned by RequestAll when a pagination marker cannot be canonicalized as JSON.
	ErrInvalidMarker = clientinternal.ErrInvalidMarker
	// ErrInvalidMaxPages is returned when RequestAllOptions.MaxPages is negative.
	ErrInvalidMaxPages = clientinternal.ErrInvalidMaxPages
	// ErrMaxPagesExceeded is returned when RequestAll reaches MaxPages while more pages remain.
	ErrMaxPagesExceeded = clientinternal.ErrMaxPagesExceeded
	// ErrInvalidLimit is returned when a query helper receives a negative limit.
	ErrInvalidLimit = clientinternal.ErrInvalidLimit

	// fees

	// ErrInvalidFeeValue is returned when fee configuration is not a finite, non-negative decimal value.
	ErrInvalidFeeValue = clientinternal.ErrInvalidFeeValue
	// ErrFeeHasTooManyDecimals is returned when an XRP fee cannot be represented as whole drops.
	ErrFeeHasTooManyDecimals = clientinternal.ErrFeeHasTooManyDecimals
	// ErrCouldNotGetBaseFeeXrp is returned when BaseFeeXrp cannot be retrieved from ServerInfo.
	ErrCouldNotGetBaseFeeXrp = clientinternal.ErrCouldNotGetBaseFeeXrp
	// ErrCouldNotFetchOwnerReserve is returned when the owner reserve fee cannot be fetched.
	ErrCouldNotFetchOwnerReserve = clientinternal.ErrCouldNotFetchOwnerReserve
	// ErrLoanBrokerIDRequired is returned when LoanBrokerID is required but not provided.
	ErrLoanBrokerIDRequired = clientinternal.ErrLoanBrokerIDRequired
	// ErrCouldNotFetchLoanBroker is returned when the LoanBroker cannot be fetched.
	ErrCouldNotFetchLoanBroker = clientinternal.ErrCouldNotFetchLoanBroker
	// ErrCouldNotFetchLoanBrokerOwner is returned when the Owner field cannot be extracted from LoanBroker.
	ErrCouldNotFetchLoanBrokerOwner = clientinternal.ErrCouldNotFetchLoanBrokerOwner
	// ErrCounterpartyRequired was returned when Counterparty was required but not provided.
	//
	// Deprecated: fee calculation no longer returns this error. It will be removed in a future version.
	ErrCounterpartyRequired = clientinternal.ErrCounterpartyRequired

	// account

	// ErrAccountCannotBeDeleted is returned when associated objects prevent account deletion.
	ErrAccountCannotBeDeleted = clientinternal.ErrAccountCannotBeDeleted
	// ErrAccountHasSponsorshipObligations is returned when SponsoringOwnerCount or SponsoringAccountCount is present.
	ErrAccountHasSponsorshipObligations = clientinternal.ErrAccountHasSponsorshipObligations
	// ErrAccountDeleteSponsorMismatch is returned when the account's Sponsor does not match the supplied AccountDelete Destination.
	ErrAccountDeleteSponsorMismatch = clientinternal.ErrAccountDeleteSponsorMismatch

	// payment

	// ErrAmountAndDeliverMaxMustBeIdentical is returned when Amount and DeliverMax fields are not identical.
	ErrAmountAndDeliverMaxMustBeIdentical = clientinternal.ErrAmountAndDeliverMaxMustBeIdentical

	// config

	// ErrEmptyURL is returned when the provided URL is empty (no port or IP specified).
	ErrEmptyURL = errors.New("empty port and IP provided")
	// ErrNilHTTPClient is returned when RPC configuration contains a nil HTTP client.
	ErrNilHTTPClient = errors.New("rpc HTTP client must not be nil")
	// ErrResponseErrorFieldIsNotAString is returned when an RPC response contains a non-string error field.
	ErrResponseErrorFieldIsNotAString = errors.New("rpc response error field must be a string")
	// errTooManyRedirects matches the net/http default redirect limit error.
	errTooManyRedirects = errors.New("stopped after 10 redirects")
	// ErrInsecureAuthorization is returned when RPC authorization cannot be guaranteed to use HTTPS across redirects.
	ErrInsecureAuthorization = errors.New("rpc authorization requires an HTTPS endpoint and redirect-safe HTTP client")
	// ErrAuthorizationRequestFailed replaces an authorized request error whose diagnostic exposed credential material.
	ErrAuthorizationRequestFailed = errors.New("authorized RPC request failed")
	// ErrResponseTooLarge is returned when an RPC response body exceeds the configured limit.
	ErrResponseTooLarge = errors.New("rpc response body exceeds maximum size")
)

// Dynamic errors

// ClientError represents a dynamic error with a custom error message string from the RPC client.
type ClientError struct {
	ErrorString string
}

// Error returns the error message string for ClientError.
func (e *ClientError) Error() string {
	return e.ErrorString
}

// ErrFailedToMarshalJSONRPCRequest is returned when JSON-RPC request marshaling fails.
type ErrFailedToMarshalJSONRPCRequest struct {
	Method string
	Params any
	Err    error
}

// Error implements the error interface for ErrFailedToMarshalJSONRPCRequest.
func (e ErrFailedToMarshalJSONRPCRequest) Error() string {
	return fmt.Sprintf("failed to marshal JSON-RPC request for method %s with parameters %+v: %v", e.Method, e.Params, e.Err)
}

// Unwrap returns the underlying marshaling error.
func (e ErrFailedToMarshalJSONRPCRequest) Unwrap() error {
	return e.Err
}

// ErrFailedToParseFee was returned when fee parsing failed.
//
// Deprecated: fee calculation no longer returns this error. It will be removed in a future version.
type ErrFailedToParseFee struct {
	Fee string
	Err error
}

// Error implements the error interface for ErrFailedToParseFee
func (e ErrFailedToParseFee) Error() string {
	return fmt.Sprintf("failed to parse fee: %q: %v", e.Fee, e.Err)
}
