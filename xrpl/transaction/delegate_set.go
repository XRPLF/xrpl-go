package transaction

import (
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/binary-codec/definitions"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// PermissionsMaxLength is the maximum number of permissions that can be delegated in a single transaction.
	PermissionsMaxLength = 10
)

// NonDelegatableTransactionsMap defines the set of transaction types that cannot be delegated.
var NonDelegatableTransactionsMap = map[string]uint8{
	AccountSetTx.String():              0,
	SetRegularKeyTx.String():           0,
	SignerListSetTx.String():           0,
	DelegateSetTx.String():             0,
	AccountDeleteTx.String():           0,
	BatchTx.String():                   0,
	SponsorshipTransferTx.String():     0,
	VaultCreateTx.String():             0,
	VaultSetTx.String():                0,
	VaultDeleteTx.String():             0,
	VaultDepositTx.String():            0,
	VaultWithdrawTx.String():           0,
	VaultClawbackTx.String():           0,
	LoanBrokerSetTx.String():           0,
	LoanBrokerDeleteTx.String():        0,
	LoanBrokerCoverDepositTx.String():  0,
	LoanBrokerCoverWithdrawTx.String(): 0,
	LoanBrokerCoverClawbackTx.String(): 0,
	LoanSetTx.String():                 0,
	LoanDeleteTx.String():              0,
	LoanManageTx.String():              0,
	LoanPayTx.String():                 0,
	// rippled marks ConfidentialMPTConvert Delegation::NotDelegable in transactions.macro.
	// The other four original XLS-96 confidential MPT types are Delegable.
	ConfidentialMPTConvertTx.String(): 0,
	// rippled defaults ConfidentialMPTHolderKeyUpdate, TransactionProposalCancel, and
	// TransactionProposalCreate to Delegation::NotDelegable in transactions.macro.
	// ConfidentialMPTMirrorUpdate is Delegable.
	// TODO: replace these string literals with TxType constants once those xrpld 3.5.0 transactions are modeled.
	"ConfidentialMPTHolderKeyUpdate": 0,
	"TransactionProposalCancel":      0,
	"TransactionProposalCreate":      0,
	// Pseudo transactions below:
	EnableAmendmentTx.String(): 0,
	SetFeeTx.String():          0,
	UNLModifyTx.String():       0,
}

// DelegateSet allows an account to delegate a set of permissions to another account.
//
// Example:
//
// ```json
//
//	{
//	    "Account": "rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
//	    "TransactionType": "DelegateSet",
//	    "Authorize": "rGWrZyQqhTp9Xu7G5Pkayo7bXjH4k4QYpf",
//	    "Permissions": [
//	        {
//	            "Permission": {
//	                "PermissionValue": "Payment"
//	            }
//	        },
//	        {
//	            "Permission": {
//	                "PermissionValue": "TrustlineAuthorize"
//	            }
//	        }
//	    ],
//	    "Fee": "12",
//	    "Sequence": 1
//	}
//
// ```
type DelegateSet struct {
	BaseTx
	// The authorized account.
	Authorize types.Address `json:"Authorize"`
	// The transaction permissions that the account has been granted.
	// A present empty list deletes the Delegate object.
	Permissions []types.Permission `json:"Permissions"`
}

// TxType returns the type of the transaction (DelegateSet).
func (*DelegateSet) TxType() TxType {
	return DelegateSetTx
}

// Flatten returns the flattened map of the DelegateSet transaction.
func (d *DelegateSet) Flatten() FlatTransaction {
	flattened := d.BaseTx.Flatten()

	flattened["TransactionType"] = d.TxType().String()

	if d.Authorize != "" {
		flattened["Authorize"] = d.Authorize.String()
	}

	if d.Permissions != nil {
		flattenedPermissions := make([]any, len(d.Permissions))
		for i, permission := range d.Permissions {
			flattenedPermissions[i] = permission.Flatten()
		}
		flattened["Permissions"] = flattenedPermissions
	}

	return flattened
}

// Validate validates the DelegateSet transaction and ensures all fields are correct.
func (d *DelegateSet) Validate() (bool, error) {
	_, err := d.BaseTx.Validate()
	if err != nil {
		return false, err
	}

	if !addresscodec.IsValidAddress(d.Authorize.String()) {
		return false, ErrInvalidDestination
	}

	// Authorize and Account must be different
	if sameAccountAddress(d.Authorize, d.Account) {
		return false, ErrDelegateSetAuthorizeAccountConflict
	}

	// A nil Permissions slice is absent. A present empty slice deletes the Delegate object.
	if d.Permissions == nil {
		return false, ErrDelegateSetPermissionMalformed
	}

	if len(d.Permissions) > PermissionsMaxLength {
		return false, ErrDelegateSetPermissionsMaxLength
	}

	// Track permission values to check for duplicates
	permissionValueSet := make(map[string]uint8)

	for _, permission := range d.Permissions {
		// Validate permission structure using the Permission's own validation
		if !permission.Permission.IsValid() {
			return false, ErrDelegateSetEmptyPermissionValue
		}

		permissionValue := permission.Permission.PermissionValue

		// Check if it's a non-delegatable transaction
		if _, isNonDelegatable := NonDelegatableTransactionsMap[permissionValue]; isNonDelegatable {
			return false, ErrDelegateSetNonDelegatableTransaction
		}

		// Check if it's a recognized delegatable permission
		if _, err := definitions.Get().GetDelegatablePermissionValueByName(permissionValue); err != nil {
			return false, fmt.Errorf("%w: %q", ErrDelegateSetInvalidPermissionValue, permissionValue)
		}

		// Add to set for duplicate detection
		permissionValueSet[permissionValue] = 0
	}

	// Check for duplicates by comparing lengths.
	if len(d.Permissions) != len(permissionValueSet) {
		return false, ErrDelegateSetDuplicatePermissions
	}

	return true, nil
}
