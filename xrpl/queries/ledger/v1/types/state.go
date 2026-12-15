//revive:disable:var-naming
package types

import ledgertypes "github.com/XRPLF/xrpl-go/xrpl/queries/ledger/types"

// State aliases xrpl/queries/ledger/types.State because v1 and v2 ledger_data
// responses share the same state entry representation.
type State = ledgertypes.State
