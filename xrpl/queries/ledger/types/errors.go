//revive:disable:var-naming
package types

import "errors"

// ErrInvalidStateField is returned when a present index, data, or LedgerEntryType
// field in a ledger_data state entry is not a JSON string.
var ErrInvalidStateField = errors.New("ledger_data: state field must be a string")
