package hash

import (
	"errors"

	"github.com/XRPLF/xrpl-go/binary-codec/serdes"
	clientinternal "github.com/XRPLF/xrpl-go/xrpl/internal/client"
)

var (
	// transaction signature

	// ErrNonSignedTransaction indicates that a transaction lacks the required signature fields.
	ErrNonSignedTransaction = errors.New("transaction must have at least one of TxnSignature, Signers, or SigningPubKey")
	// ErrMissingSignature is no longer returned.
	//
	// Deprecated: SignTx and SignTxBlob now return ErrNonSignedTransaction or
	// ErrInvalidSignedTransaction.
	ErrMissingSignature = ErrNonSignedTransaction
	// ErrInvalidSignedTransaction is returned when signing fields are incomplete, empty,
	// malformed, or mixed between single-sign and multisign forms.
	ErrInvalidSignedTransaction = clientinternal.ErrInvalidSignedTransaction
	// ErrNilTransaction is returned when a nil transaction map is passed to TxSigning.
	ErrNilTransaction = clientinternal.ErrNilTransaction
	// ErrAmountAndDeliverMaxMustBeIdentical is returned when a Payment carries conflicting Amount and DeliverMax values.
	ErrAmountAndDeliverMaxMustBeIdentical = clientinternal.ErrAmountAndDeliverMaxMustBeIdentical

	// ledger objects

	// ErrInvalidMPTokenIssuanceID is returned when an MPTokenIssuanceID is not 48 hex characters.
	ErrInvalidMPTokenIssuanceID = errors.New("issuance ID must be 48 hex chars (24 bytes)")
	// ErrInvalidHex is returned when a hexadecimal input is empty or cannot be decoded.
	ErrInvalidHex = errors.New("invalid hexadecimal input")
	// ErrSameTrustlineAccounts is returned when both addresses passed to Trustline decode to the same account ID.
	ErrSameTrustlineAccounts = errors.New("trustline addresses must be distinct")
	// ErrInvalidCurrencyCode is returned when a trustline currency code is neither a 3-character standard code nor a 40-character hex code.
	ErrInvalidCurrencyCode = errors.New("currency code must be a 3-character ASCII code or 40-character hex string")

	// SHAMap and ledger trees

	// ErrInvalidSHAMapTag is returned when a SHAMap node tag is not a 64-character hex string.
	ErrInvalidSHAMapTag = errors.New("SHAMap tag must be 64 hex chars (32 bytes)")
	// ErrDuplicateSHAMapNode is returned when adding a node whose tag already exists in the SHAMap.
	ErrDuplicateSHAMapNode = errors.New("tried to add a node to a SHAMap that was already in there")
	// ErrVariableLengthOverflow is returned when an encoded item exceeds the XRPL variable-length prefix limit.
	ErrVariableLengthOverflow = serdes.ErrLengthPrefixTooLong
	// ErrMissingLedgerEntryIndex is returned when a ledger state entry omits its index string.
	ErrMissingLedgerEntryIndex = errors.New("ledger entry is missing string index field")
	// ErrMissingTransactionMetadata is returned when a transaction in TxTree omits its metadata object.
	ErrMissingTransactionMetadata = errors.New("transaction is missing metadata object")
	// ErrInvalidTransactionMetadata is returned when transaction metadata is not a JSON object.
	ErrInvalidTransactionMetadata = errors.New("transaction metadata must be a JSON object")
	// ErrInvalidTransactionEnvelope is returned when a TxTree entry containing tx_json is malformed
	// or carries unexpected top-level fields alongside tx_json.
	ErrInvalidTransactionEnvelope = errors.New("invalid transaction envelope")
	// ErrInvalidLedgerHeader is returned when a ledger header field cannot be encoded.
	ErrInvalidLedgerHeader = errors.New("invalid ledger header field")
	// ErrMissingTransactions is returned when Ledger is called with nil Transactions.
	ErrMissingTransactions = errors.New("transactions is missing from the ledger")
	// ErrMissingAccountState is returned when Ledger is called with nil AccountState.
	ErrMissingAccountState = errors.New("accountState is missing from the ledger")
	// ErrTransactionHashMismatch is returned when the header transaction_hash does not match the computed TxTree hash.
	ErrTransactionHashMismatch = errors.New("transactionHash in header does not match computed hash of transactions")
	// ErrStateHashMismatch is returned when the header account_hash does not match the computed StateTree hash.
	ErrStateHashMismatch = errors.New("stateHash in header does not match computed hash of state")

	errUnexpectedSHAMapNodeType = errors.New("unexpected SHAMap node type")
)
