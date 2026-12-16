//revive:disable:var-naming
package common

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/pkg/typecheck"
)

const (
	txHashHexLen    = 64
	ctidHexLen      = 16
	maxTxLedgerSpan = 1000
)

// ValidateTxLookup validates the stateless identifier and bounded ledger range rules
// shared by v1 and v2 tx requests.
func ValidateTxLookup(txHash, ctid string, minLedger, maxLedger LedgerIndex, invalidErr error) error {
	hasTx := txHash != ""
	hasCTID := ctid != ""
	if hasTx == hasCTID {
		return invalidErr
	}
	if hasTx && !isValidTxHash(txHash) {
		return fmt.Errorf("%w: %w", invalidErr, ErrInvalidTxHash)
	}
	if hasCTID && !isValidCTID(ctid) {
		return fmt.Errorf("%w: %w", invalidErr, ErrInvalidCTID)
	}
	if minLedger > 0 && maxLedger > 0 {
		if minLedger > maxLedger {
			return fmt.Errorf("%w: %w", invalidErr, ErrInvalidLedgerRange)
		}
		if maxLedger-minLedger > maxTxLedgerSpan {
			return fmt.Errorf("%w: %w", invalidErr, ErrExcessiveTxLedgerRange)
		}
	}
	return nil
}

func isValidTxHash(hash string) bool {
	return hash == "0" || (len(hash) == txHashHexLen && typecheck.IsHex(hash))
}

func isValidCTID(ctid string) bool {
	return len(ctid) == ctidHexLen && (ctid[0] == 'C' || ctid[0] == 'c') && typecheck.IsHex(ctid)
}
