package transaction

import (
	"bytes"
	"errors"
	"strconv"
	"strings"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// LoanBrokerCoverClawback claws back the First-Loss Capital from the Loan Broker.
// The transaction can only be submitted by the Issuer of the Loan asset.
// Furthermore, the transaction can only clawback funds up to the minimum cover required for the current loans.
//
// ```json
//
//	{
//	  "TransactionType": "LoanBrokerCoverClawback",
//	  "Account": "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
//	  "LoanBrokerID": "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430",
//	  "Amount": {
//	    "currency": "USD",
//	    "issuer": "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
//	    "value": "1000"
//	  }
//	}
//
// ```
type LoanBrokerCoverClawback struct {
	BaseTx
	// The Loan Broker ID from which to withdraw First-Loss Capital.
	// Must be provided if the Amount is an MPT, or Amount is an IOU
	// and issuer is specified as the Account submitting the transaction.
	LoanBrokerID *types.LoanBrokerID `json:",omitempty"`
	// The First-Loss Capital amount to clawback.
	// If the amount is 0 or not provided, clawback funds up to LoanBroker.DebtTotal * LoanBroker.CoverRateMinimum.
	Amount types.CurrencyAmount `json:",omitempty"`
}

// TxType returns the TxType for LoanBrokerCoverClawback transactions.
func (tx *LoanBrokerCoverClawback) TxType() TxType {
	return LoanBrokerCoverClawbackTx
}

// Flatten returns a map representation of the LoanBrokerCoverClawback transaction for JSON-RPC submission.
func (tx *LoanBrokerCoverClawback) Flatten() FlatTransaction {
	flattened := tx.BaseTx.Flatten()

	flattened["TransactionType"] = tx.TxType().String()

	if tx.Account != "" {
		flattened["Account"] = tx.Account.String()
	}

	if tx.LoanBrokerID != nil {
		flattened["LoanBrokerID"] = string(*tx.LoanBrokerID)
	}

	if tx.Amount != nil {
		flattened["Amount"] = tx.Amount.Flatten()
	}

	return flattened
}

// Validate checks LoanBrokerCoverClawback transaction fields and returns false with an error if invalid.
func (tx *LoanBrokerCoverClawback) Validate() (bool, error) {
	accountID, _, err := tx.validateBase()
	if err != nil {
		return false, err
	}

	hasLoanBrokerID := tx.LoanBrokerID != nil
	if hasLoanBrokerID {
		if !isNonZeroHex256(tx.LoanBrokerID.Value()) {
			return false, ErrLoanBrokerCoverClawbackLoanBrokerIDInvalid
		}
	}

	if tx.Amount != nil {
		switch amt := tx.Amount.(type) {
		case types.IssuedCurrencyAmount:
			if err := validateClawbackIssuedAmount(amt, accountID, hasLoanBrokerID); err != nil {
				return false, err
			}
		case *types.IssuedCurrencyAmount:
			if amt == nil {
				return false, ErrLoanBrokerCoverClawbackAmountInvalidType
			}
			if err := validateClawbackIssuedAmount(*amt, accountID, hasLoanBrokerID); err != nil {
				return false, err
			}
		case types.MPTCurrencyAmount:
			if err := validateClawbackMPTAmount(amt, hasLoanBrokerID); err != nil {
				return false, err
			}
		case *types.MPTCurrencyAmount:
			if amt == nil {
				return false, ErrLoanBrokerCoverClawbackAmountInvalidType
			}
			if err := validateClawbackMPTAmount(*amt, hasLoanBrokerID); err != nil {
				return false, err
			}
		default:
			return false, ErrLoanBrokerCoverClawbackAmountInvalidType
		}
	}

	// At least one of LoanBrokerID or Amount must be provided.
	if !hasLoanBrokerID && tx.Amount == nil {
		return false, ErrLoanBrokerCoverClawbackLoanBrokerIDOrAmountRequired
	}

	return true, nil
}

func validateClawbackIssuedAmount(amt types.IssuedCurrencyAmount, accountID []byte, hasLoanBrokerID bool) error {
	if ok, err := IsIssuedCurrency(amt); !ok {
		if errors.Is(err, ErrInvalidTokenValue) {
			if isZero, verifyErr := bctypes.VerifyIOUValue(amt.Value); verifyErr == nil && !isZero && strings.HasPrefix(amt.Value, "-") {
				return ErrLoanBrokerCoverClawbackAmountNegative
			}
		}
		return err
	}
	if !hasLoanBrokerID {
		issuerID, _, err := decodeAddressAccountID(amt.Issuer)
		if err != nil {
			return ErrInvalidIssuer
		}
		if addresscodec.IsZeroAccountID(issuerID) {
			return ErrLoanBrokerCoverClawbackIssuerZero
		}
		if bytes.Equal(accountID, issuerID) {
			return ErrLoanBrokerCoverClawbackSameAccount
		}
	}
	return nil
}

func validateClawbackMPTAmount(amt types.MPTCurrencyAmount, hasLoanBrokerID bool) error {
	if ok, err := IsMPTCurrency(amt); !ok {
		if errors.Is(err, ErrInvalidMPTValue) && isNegativeIntegerString(amt.Value) {
			return ErrLoanBrokerCoverClawbackAmountNegative
		}
		return err
	}
	if !hasLoanBrokerID {
		return ErrLoanBrokerCoverClawbackMPTRequiresLoanBrokerID
	}
	return nil
}

func isNegativeIntegerString(s string) bool {
	if !strings.HasPrefix(s, "-") {
		return false
	}
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		return v < 0
	}
	return false
}
