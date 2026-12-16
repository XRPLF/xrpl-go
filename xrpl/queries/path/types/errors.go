//revive:disable:var-naming
package types

import (
	"errors"

	txtypes "github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// ErrInvalidCredentials is returned when deposit_authorized credentials is non-nil and not
// 1 to 8 distinct, nonzero 64-character hexadecimal credential IDs.
var ErrInvalidCredentials = errors.New("deposit_authorized: credentials must contain 1 to 8 distinct nonzero 64-character hex IDs")

// ValidateDepositAuthorized validates the stateless credentials rules shared by v1 and v2
// deposit_authorized requests. Ledger selector precedence is left to the server (Clio accepts
// both ledger_hash and ledger_index, prioritizing ledger_hash).
func ValidateDepositAuthorized(credentials txtypes.CredentialIDs) error {
	if credentials != nil && !credentials.IsValid() {
		return ErrInvalidCredentials
	}
	return nil
}
