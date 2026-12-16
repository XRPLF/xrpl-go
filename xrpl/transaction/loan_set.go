package transaction

import (
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// LoanSetMaxDataLength is the maximum length in characters for the Data field.
	LoanSetMaxDataLength = 512
	// LoanSetMaxOverPaymentFeeRate is the maximum value for OverpaymentFee (100000 = 100%).
	LoanSetMaxOverPaymentFeeRate = 100_000
	// LoanSetMaxInterestRate is the maximum value for InterestRate (100000 = 100%).
	LoanSetMaxInterestRate = 100_000
	// LoanSetMaxLateInterestRate is the maximum value for LateInterestRate (100000 = 100%).
	LoanSetMaxLateInterestRate = 100_000
	// LoanSetMaxCloseInterestRate is the maximum value for CloseInterestRate (100000 = 100%).
	LoanSetMaxCloseInterestRate = 100_000
	// LoanSetMaxOverPaymentInterestRate is the maximum value for OverpaymentInterestRate (100000 = 100%).
	LoanSetMaxOverPaymentInterestRate = 100_000
	// LoanSetMinPaymentInterval is the minimum value for PaymentInterval in seconds.
	LoanSetMinPaymentInterval = 60
	// LoanSetDefaultPaymentInterval is the default PaymentInterval in seconds applied by xrpld when omitted.
	LoanSetDefaultPaymentInterval = 60
	// LoanSetMinGracePeriod is the minimum and default value for GracePeriod in seconds.
	LoanSetMinGracePeriod = 60
)

// LoanSetFlags represents flags for LoanSet transactions.
const (
	// TfLoanOverpayment indicates that the loan supports over payments.
	TfLoanOverpayment uint32 = 0x00010000
)

// CounterpartySignature represents the signature of the counterparty over the transaction.
type CounterpartySignature struct {
	// The Public Key to be used to verify the validity of the signature.
	SigningPubKey string `json:",omitempty"`
	// The signature of over all signing fields.
	TxnSignature string `json:",omitempty"`
	// An array of transaction signatures from the Counterparty signers to indicate their approval of this transaction.
	Signers []types.Signer `json:",omitempty"`
}

func (cs *CounterpartySignature) isEmpty() bool {
	return cs.SigningPubKey == "" && cs.TxnSignature == "" && len(cs.Signers) == 0
}

// Flatten returns a map representation of the CounterpartySignature for JSON-RPC submission.
func (cs *CounterpartySignature) Flatten() map[string]any {
	flattened := make(map[string]any)
	if cs.SigningPubKey != "" {
		flattened["SigningPubKey"] = cs.SigningPubKey
	}
	if cs.TxnSignature != "" {
		flattened["TxnSignature"] = cs.TxnSignature
	}
	if len(cs.Signers) > 0 {
		flattenedSigners := make([]map[string]any, len(cs.Signers))
		for i := range cs.Signers {
			flattenedSigners[i] = cs.Signers[i].Flatten()
		}
		flattened["Signers"] = flattenedSigners
	}
	return flattened
}

// LoanSet creates a new Loan object.
//
// ```json
//
//	{
//	  "TransactionType": "LoanSet",
//	  "Account": "rHLLL3Z7uBLK49yZcMaj8FAP7DU12Nw5A5",
//	  "LoanBrokerID": "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
//	  "PrincipalRequested": "100000"
//	}
//
// ```
type LoanSet struct {
	BaseTx
	// The Loan Broker ID associated with the loan (non-zero 64-character hex string).
	LoanBrokerID string
	// The principal amount requested by the Borrower. Must be a positive XRPL STNumber.
	PrincipalRequested types.XRPLNumber
	// The signature of the counterparty over the transaction.
	CounterpartySignature *CounterpartySignature `json:",omitempty"`
	// The address of the counterparty of the Loan. Required on inner Batch transactions.
	Counterparty *types.Address `json:",omitempty"`
	// Arbitrary metadata in even-length hex format up to 256 bytes (512 hex chars).
	// Nil omits the field; a non-nil pointer to "" is preserved on the wire.
	Data *types.Data `json:",omitempty"`
	// A nominal funds amount paid to the LoanBroker.Owner when the Loan is created.
	// Must be in [0, PrincipalRequested] when set.
	LoanOriginationFee *types.XRPLNumber `json:",omitempty"`
	// A nominal amount paid to the LoanBroker.Owner with every Loan payment.
	// Must be non-negative when set.
	LoanServiceFee *types.XRPLNumber `json:",omitempty"`
	// A nominal funds amount paid to the LoanBroker.Owner when a payment is late.
	// Must be non-negative when set.
	LatePaymentFee *types.XRPLNumber `json:",omitempty"`
	// A nominal funds amount paid to the LoanBroker.Owner when an early full repayment is made.
	// Must be non-negative when set.
	ClosePaymentFee *types.XRPLNumber `json:",omitempty"`
	// A fee charged on overpayments in 1/10th basis points. Valid values are between 0 and 100000 inclusive. (0 - 100%)
	OverpaymentFee *uint32 `json:",omitempty"`
	// Annualized interest rate of the Loan in 1/10th basis points. Valid values are between 0 and 100000 inclusive. (0 - 100%)
	InterestRate *types.InterestRate `json:",omitempty"`
	// A premium added to the interest rate for late payments in 1/10th basis points.
	// Valid values are between 0 and 100000 inclusive. (0 - 100%)
	LateInterestRate *types.InterestRate `json:",omitempty"`
	// A Fee Rate charged for repaying the Loan early in 1/10th basis points.
	// Valid values are between 0 and 100000 inclusive. (0 - 100%)
	CloseInterestRate *types.InterestRate `json:",omitempty"`
	// An interest rate charged on over payments in 1/10th basis points. Valid values are between 0 and 100000 inclusive. (0 - 100%)
	OverpaymentInterestRate *types.InterestRate `json:",omitempty"`
	// The total number of payments to be made against the Loan.
	PaymentTotal *types.PaymentTotal `json:",omitempty"`
	// Number of seconds between Loan payments.
	PaymentInterval *types.PaymentInterval `json:",omitempty"`
	// The number of seconds after the Loan's Payment Due Date can be Defaulted.
	GracePeriod *types.GracePeriod `json:",omitempty"`
}

// TxType returns the TxType for LoanSet transactions.
func (tx *LoanSet) TxType() TxType {
	return LoanSetTx
}

// SetLoanOverpaymentFlag sets the TfLoanOverpayment flag, indicating that the loan supports over payments.
func (tx *LoanSet) SetLoanOverpaymentFlag() {
	tx.Flags |= TfLoanOverpayment
}

// Flatten returns a map representation of the LoanSet transaction for JSON-RPC submission.
func (tx *LoanSet) Flatten() FlatTransaction {
	flattened := tx.BaseTx.Flatten()

	flattened["TransactionType"] = tx.TxType().String()

	if tx.Account != "" {
		flattened["Account"] = tx.Account.String()
	}

	flattened["LoanBrokerID"] = tx.LoanBrokerID
	flattened["PrincipalRequested"] = tx.PrincipalRequested.String()

	if tx.CounterpartySignature != nil {
		flattened["CounterpartySignature"] = tx.CounterpartySignature.Flatten()
	}

	if tx.Counterparty != nil {
		flattened["Counterparty"] = tx.Counterparty.String()
	}

	if tx.Data != nil {
		flattened["Data"] = string(*tx.Data)
	}

	if tx.LoanOriginationFee != nil {
		flattened["LoanOriginationFee"] = tx.LoanOriginationFee.String()
	}

	if tx.LoanServiceFee != nil {
		flattened["LoanServiceFee"] = tx.LoanServiceFee.String()
	}

	if tx.LatePaymentFee != nil {
		flattened["LatePaymentFee"] = tx.LatePaymentFee.String()
	}

	if tx.ClosePaymentFee != nil {
		flattened["ClosePaymentFee"] = tx.ClosePaymentFee.String()
	}

	// Preserve explicit zero on all optional numeric pointers so Flatten matches
	// json.Marshal and never drops fields with non-zero xrpld defaults (1 for
	// PaymentTotal, 60 for PaymentInterval and GracePeriod).
	if tx.OverpaymentFee != nil {
		flattened["OverpaymentFee"] = *tx.OverpaymentFee
	}

	if tx.InterestRate != nil {
		flattened["InterestRate"] = uint32(*tx.InterestRate)
	}

	if tx.LateInterestRate != nil {
		flattened["LateInterestRate"] = uint32(*tx.LateInterestRate)
	}

	if tx.CloseInterestRate != nil {
		flattened["CloseInterestRate"] = uint32(*tx.CloseInterestRate)
	}

	if tx.OverpaymentInterestRate != nil {
		flattened["OverpaymentInterestRate"] = uint32(*tx.OverpaymentInterestRate)
	}

	if tx.PaymentTotal != nil {
		flattened["PaymentTotal"] = uint32(*tx.PaymentTotal)
	}

	if tx.PaymentInterval != nil {
		flattened["PaymentInterval"] = uint32(*tx.PaymentInterval)
	}

	if tx.GracePeriod != nil {
		flattened["GracePeriod"] = uint32(*tx.GracePeriod)
	}

	return flattened
}

// Validate checks LoanSet transaction fields against xrpld preflight rules and returns false with an error if invalid.
// It validates BaseTx, a non-zero LoanBrokerID, positive STNumber PrincipalRequested,
// non-negative STNumber fees (with LoanOriginationFee <= PrincipalRequested), even-length
// Data up to 256 bytes (allowing an explicit empty string), rate and schedule bounds,
// inner Batch Counterparty presence, and CounterpartySignature structure.
func (tx *LoanSet) Validate() (bool, error) {
	if ok, err := tx.BaseTx.Validate(); !ok {
		return false, err
	}

	if tx.LoanBrokerID == "" {
		return false, ErrLoanSetLoanBrokerIDRequired
	}

	if !isNonZeroHex256(tx.LoanBrokerID) {
		return false, ErrLoanSetLoanBrokerIDInvalid
	}

	if tx.PrincipalRequested == "" {
		return false, ErrLoanSetPrincipalRequestedRequired
	}

	principalRequested, err := parseXRPLNumber(tx.PrincipalRequested, ErrLoanSetPrincipalRequestedInvalid)
	if err != nil {
		return false, err
	}
	if principalRequested.Sign() <= 0 {
		return false, ErrLoanSetPrincipalRequestedNotPositive
	}

	if tx.Data != nil && *tx.Data != "" {
		if !isHexBlobUpTo(tx.Data.Value(), LoanSetMaxDataLength/2) {
			return false, ErrLoanSetDataInvalid
		}
	}

	isInnerBatch := tx.isInnerBatch()

	// xrpld gates this requirement on featureBatchV1_1; client validation
	// enforces it unconditionally so inner Batch LoanSets do not omit Counterparty.
	if tx.Counterparty == nil && isInnerBatch {
		return false, ErrLoanSetInnerBatchCounterpartyRequired
	}
	if tx.Counterparty != nil && !addresscodec.IsValidAddress(tx.Counterparty.String()) {
		return false, ErrLoanSetCounterpartyInvalid
	}

	// CounterpartySignature is optional: the first party builds and signs a LoanSet before
	// the counterparty signs it, inner Batch transactions omit it or pass an empty object,
	// and xrpld stores a proposed LoanSet unsigned. Simulation requires the field to be
	// present, though it accepts an empty object or unsigned placeholders.
	if tx.CounterpartySignature != nil {
		var err error
		if isInnerBatch {
			if !tx.CounterpartySignature.isEmpty() {
				err = errCounterpartySignatureInnerBatchNotEmpty
			}
		} else {
			err = validateCounterpartySignature(tx.CounterpartySignature)
		}
		if err != nil {
			return false, fmt.Errorf("%w: %w", ErrInvalidCounterpartySignature, err)
		}
	}

	if tx.OverpaymentFee != nil && *tx.OverpaymentFee > LoanSetMaxOverPaymentFeeRate {
		return false, ErrLoanSetOverpaymentFeeInvalid
	}

	if tx.InterestRate != nil && *tx.InterestRate > LoanSetMaxInterestRate {
		return false, ErrLoanSetInterestRateInvalid
	}

	if tx.LateInterestRate != nil && *tx.LateInterestRate > LoanSetMaxLateInterestRate {
		return false, ErrLoanSetLateInterestRateInvalid
	}

	if tx.CloseInterestRate != nil && *tx.CloseInterestRate > LoanSetMaxCloseInterestRate {
		return false, ErrLoanSetCloseInterestRateInvalid
	}

	if tx.OverpaymentInterestRate != nil && *tx.OverpaymentInterestRate > LoanSetMaxOverPaymentInterestRate {
		return false, ErrLoanSetOverpaymentInterestRateInvalid
	}

	if flag.Contains(tx.Flags, TfLoanOverpayment) {
		var overpaymentRateSum uint64
		if tx.OverpaymentInterestRate != nil {
			overpaymentRateSum += uint64(*tx.OverpaymentInterestRate)
		}
		if tx.OverpaymentFee != nil {
			overpaymentRateSum += uint64(*tx.OverpaymentFee)
		}
		if overpaymentRateSum >= LoanSetMaxOverPaymentInterestRate {
			return false, ErrLoanSetOverpaymentRateSumTooHigh
		}
	}

	paymentInterval := uint32(LoanSetDefaultPaymentInterval)
	if tx.PaymentInterval != nil {
		paymentInterval = tx.PaymentInterval.Value()
		if paymentInterval < LoanSetMinPaymentInterval {
			return false, ErrLoanSetPaymentIntervalInvalid
		}
	}

	if tx.PaymentTotal != nil && *tx.PaymentTotal == 0 {
		return false, ErrLoanSetPaymentTotalInvalid
	}

	if tx.GracePeriod != nil {
		gracePeriod := tx.GracePeriod.Value()
		if gracePeriod < LoanSetMinGracePeriod || gracePeriod > paymentInterval {
			return false, ErrLoanSetGracePeriodInvalid
		}
	}

	if tx.LoanOriginationFee != nil {
		originationFee, err := parseXRPLNumber(*tx.LoanOriginationFee, ErrLoanSetLoanOriginationFeeInvalid)
		if err != nil {
			return false, err
		}
		if originationFee.Sign() < 0 || originationFee.Cmp(principalRequested) > 0 {
			return false, ErrLoanSetLoanOriginationFeeOutOfRange
		}
	}

	if err := parseOptionalNonNegativeXRPLNumber(tx.LoanServiceFee, ErrLoanSetLoanServiceFeeInvalid, ErrLoanSetLoanServiceFeeNegative); err != nil {
		return false, err
	}

	if err := parseOptionalNonNegativeXRPLNumber(tx.LatePaymentFee, ErrLoanSetLatePaymentFeeInvalid, ErrLoanSetLatePaymentFeeNegative); err != nil {
		return false, err
	}

	if err := parseOptionalNonNegativeXRPLNumber(tx.ClosePaymentFee, ErrLoanSetClosePaymentFeeInvalid, ErrLoanSetClosePaymentFeeNegative); err != nil {
		return false, err
	}

	return true, nil
}

// validateCounterpartySignature validates non-inner CounterpartySignature structure
// without requiring or verifying cryptographic signatures.
func validateCounterpartySignature(signature *CounterpartySignature) error {
	if len(signature.Signers) > 0 {
		if signature.SigningPubKey != "" || signature.TxnSignature != "" {
			return errCounterpartySignatureSignersConflict
		}
		return validateSignerList(signature.Signers, validateCounterpartySigner)
	}
	return validateCounterpartySignatureFields(signature.SigningPubKey, signature.TxnSignature)
}

func validateCounterpartySigner(signer types.SignerData) ([]byte, error) {
	accountID, err := validateSignerAccount(signer.Account)
	if err != nil {
		return nil, err
	}
	if err := validateCounterpartySignatureFields(signer.SigningPubKey, signer.TxnSignature); err != nil {
		return nil, fmt.Errorf("signer: %w", err)
	}
	return accountID, nil
}

func validateCounterpartySignatureFields(pubKey, txnSig string) error {
	if pubKey != "" && !keypairs.IsValidPublicKey(pubKey) {
		return errCounterpartySignatureUnsupportedPubKey
	}
	if !isOptionalHexBlob(txnSig) {
		return errCounterpartySignatureTxnSigNotHex
	}
	if txnSig != "" && pubKey == "" {
		return errCounterpartySignatureTxnSigWithoutPubKey
	}
	return nil
}
