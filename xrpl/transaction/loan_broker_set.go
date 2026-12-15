package transaction

import (
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/xrpl/flag"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// LoanBrokerSetMaxDataLength is the maximum length in characters for the Data field.
	LoanBrokerSetMaxDataLength = 512
	// LoanBrokerSetMaxManagementFeeRate is the maximum value for ManagementFeeRate (10000 = 10%).
	LoanBrokerSetMaxManagementFeeRate = 10000
	// LoanBrokerSetMaxCoverRateMinimum is the maximum value for CoverRateMinimum (100000 = 100%).
	LoanBrokerSetMaxCoverRateMinimum = 100000
	// LoanBrokerSetMaxCoverRateLiquidation is the maximum value for CoverRateLiquidation (100000 = 100%).
	LoanBrokerSetMaxCoverRateLiquidation = 100000

	// TfLoanBrokerPrivate indicates that the LoanBroker is private and can restrict access via DomainID.
	// Requires the LendingProtocolV1_2 amendment.
	TfLoanBrokerPrivate uint32 = 0x00010000
)

// LoanBrokerSet creates a new LoanBroker object or updates an existing one.
//
// ```json
//
//	{
//	  "TransactionType": "LoanBrokerSet",
//	  "Account": "rNZ9m6AP9K7z3EVg6GhPMx36V4QmZKeWds",
//	  "VaultID": "B91CD2033E73E0DD17AF043FBD458CE7D996850A83DCED23FB122A3BFAA7F430"
//	}
//
// ```
type LoanBrokerSet struct {
	BaseTx
	// The Vault ID that the Lending Protocol will use to access liquidity (non-zero 64-character hex string).
	VaultID string
	// The Loan Broker ID that the transaction is modifying (non-zero 64-character hex string).
	// Nil or a pointer to "" selects broker creation rather than update.
	LoanBrokerID *types.LoanBrokerID `json:",omitempty"`
	// Arbitrary metadata in even-length hex format up to 256 bytes (512 hex chars).
	// Nil omits the field; a non-nil pointer to "" is emitted on the wire to clear existing metadata on update.
	Data *types.Data `json:",omitempty"`
	// The 1/10th basis point fee charged by the Lending Protocol Owner. Valid values are between 0 and 10000 inclusive (0% - 10%).
	// Immutable on update (must be nil when LoanBrokerID is non-empty).
	ManagementFeeRate *types.InterestRate `json:",omitempty"`
	// The maximum amount the protocol can owe the Vault.
	// The default value of 0 means there is no limit to the debt. Must be a non-negative STNumber
	// no greater than 9223372036854775807 (types.MaxMPTAmount). Nil or "" omits the field.
	DebtMaximum *types.XRPLNumber `json:",omitempty"`
	// The 1/10th basis point DebtTotal that the first loss capital must cover. Valid values are between 0 and 100000 inclusive.
	// Immutable on update (must be nil when LoanBrokerID is non-empty).
	CoverRateMinimum *types.InterestRate `json:",omitempty"`
	// The 1/10th basis point of minimum required first loss capital liquidated to cover a Loan default.
	// Valid values are between 0 and 100000 inclusive. Immutable on update (must be nil when LoanBrokerID is non-empty).
	CoverRateLiquidation *types.InterestRate `json:",omitempty"`
	// DomainID is the PermissionedDomain object ID that restricts access to this private LoanBroker.
	// Requires the LendingProtocolV1_2 amendment. When modifying an existing private LoanBroker,
	// a string of 64 zero digits clears the domain. rippled rejects DomainID on a public broker
	// with tecNO_PERMISSION.
	DomainID *string `json:",omitempty"`
}

// TxType returns the TxType for LoanBrokerSet transactions.
func (tx *LoanBrokerSet) TxType() TxType {
	return LoanBrokerSetTx
}

// SetLoanBrokerPrivateFlag sets the TfLoanBrokerPrivate flag, indicating that the LoanBroker is private.
// Requires the LendingProtocolV1_2 amendment.
func (tx *LoanBrokerSet) SetLoanBrokerPrivateFlag() {
	tx.Flags |= TfLoanBrokerPrivate
}

// Flatten returns a map representation of the LoanBrokerSet transaction for JSON-RPC submission.
func (tx *LoanBrokerSet) Flatten() FlatTransaction {
	flattened := tx.BaseTx.Flatten()

	flattened["TransactionType"] = tx.TxType().String()

	if tx.Account != "" {
		flattened["Account"] = tx.Account.String()
	}

	flattened["VaultID"] = tx.VaultID

	if tx.isModify() {
		flattened["LoanBrokerID"] = string(*tx.LoanBrokerID)
	}

	if tx.Data != nil {
		flattened["Data"] = string(*tx.Data)
	}

	if tx.ManagementFeeRate != nil {
		flattened["ManagementFeeRate"] = uint32(*tx.ManagementFeeRate)
	}

	if tx.DebtMaximum != nil && *tx.DebtMaximum != "" {
		flattened["DebtMaximum"] = tx.DebtMaximum.String()
	}

	if tx.CoverRateMinimum != nil {
		flattened["CoverRateMinimum"] = uint32(*tx.CoverRateMinimum)
	}

	if tx.CoverRateLiquidation != nil {
		flattened["CoverRateLiquidation"] = uint32(*tx.CoverRateLiquidation)
	}

	if tx.DomainID != nil {
		flattened["DomainID"] = *tx.DomainID
	}

	return flattened
}

// Validate checks LoanBrokerSet transaction fields against xrpld preflight rules and returns false with an error if invalid.
// It rejects zero VaultID/LoanBrokerID, immutable rate fields or TfLoanBrokerPrivate on updates,
// invalid even-length hex Data (allowing explicit "" to clear metadata), out-of-range rates or
// DebtMaximum (above types.MaxMPTAmount), mismatched cover rates, and invalid DomainID combinations.
func (tx *LoanBrokerSet) Validate() (bool, error) {
	if ok, err := tx.BaseTx.Validate(); !ok {
		return false, err
	}

	if tx.VaultID == "" {
		return false, ErrLoanBrokerSetVaultIDRequired
	}

	if !isNonZeroHex256(tx.VaultID) {
		return false, ErrLoanBrokerSetVaultIDInvalid
	}

	isModify := tx.isModify()
	if isModify {
		if !isNonZeroHex256(tx.LoanBrokerID.Value()) {
			return false, ErrLoanBrokerSetLoanBrokerIDInvalid
		}
		if tx.ManagementFeeRate != nil || tx.CoverRateMinimum != nil || tx.CoverRateLiquidation != nil {
			return false, ErrLoanBrokerSetImmutableFieldsOnUpdate
		}
	}

	if tx.Data != nil && *tx.Data != "" {
		if !isHexBlobUpTo(tx.Data.Value(), LoanBrokerSetMaxDataLength/2) {
			return false, ErrLoanBrokerSetDataInvalid
		}
	}

	if tx.ManagementFeeRate != nil && *tx.ManagementFeeRate > LoanBrokerSetMaxManagementFeeRate {
		return false, ErrLoanBrokerSetManagementFeeRateInvalid
	}

	if tx.DebtMaximum != nil && *tx.DebtMaximum != "" {
		debtMax, err := bctypes.ParseNumber(tx.DebtMaximum.String())
		if err != nil {
			return false, ErrLoanBrokerSetDebtMaximumInvalid
		}
		if debtMax.Sign() < 0 {
			return false, ErrLoanBrokerSetDebtMaximumNegative
		}
		if debtMax.Cmp(maxMPTAmountNumber) > 0 {
			return false, ErrLoanBrokerSetDebtMaximumTooHigh
		}
	}

	if tx.CoverRateMinimum != nil && *tx.CoverRateMinimum > LoanBrokerSetMaxCoverRateMinimum {
		return false, ErrLoanBrokerSetCoverRateMinimumInvalid
	}

	if tx.CoverRateLiquidation != nil && *tx.CoverRateLiquidation > LoanBrokerSetMaxCoverRateLiquidation {
		return false, ErrLoanBrokerSetCoverRateLiquidationInvalid
	}

	// Validate that either both CoverRateMinimum and CoverRateLiquidation are zero,
	// or both are non-zero.
	coverRateMinimumValue := uint32(0)
	if tx.CoverRateMinimum != nil {
		coverRateMinimumValue = tx.CoverRateMinimum.Value()
	}
	coverRateLiquidationValue := uint32(0)
	if tx.CoverRateLiquidation != nil {
		coverRateLiquidationValue = tx.CoverRateLiquidation.Value()
	}

	if (coverRateMinimumValue == 0 && coverRateLiquidationValue != 0) ||
		(coverRateMinimumValue != 0 && coverRateLiquidationValue == 0) {
		return false, ErrLoanBrokerSetCoverRatesMismatch
	}

	hasPrivateFlag := flag.Contains(tx.Flags, TfLoanBrokerPrivate)
	if isModify && hasPrivateFlag {
		return false, ErrLoanBrokerSetPrivateFlagImmutable
	}

	if tx.DomainID == nil {
		return true, nil
	}
	if isModify {
		if !IsDomainID(*tx.DomainID) {
			return false, ErrLoanBrokerSetDomainIDInvalid
		}
		return true, nil
	}
	if !hasPrivateFlag {
		return false, ErrLoanBrokerSetDomainIDRequiresPrivateFlag
	}
	if !IsNonZeroDomainID(*tx.DomainID) {
		return false, ErrLoanBrokerSetDomainIDInvalid
	}

	return true, nil
}

func (tx *LoanBrokerSet) isModify() bool {
	return tx.LoanBrokerID != nil && *tx.LoanBrokerID != ""
}
