// Package common defines ledger selectors, request fields, warnings and validation
// shared by XRPL queries.
//
//revive:disable:var-naming
package common

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// LedgerSpecifier defines an interface for types that can represent a ledger identifier as a string.
type LedgerSpecifier interface {
	Ledger() string
}

// UnmarshalLedgerSpecifier parses JSON data into a LedgerSpecifier, handling both string and numeric forms.
// Empty or null inputs return (nil, nil).
func UnmarshalLedgerSpecifier(data []byte) (LedgerSpecifier, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	switch trimmed[0] {
	case '"':
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, err
		}
		switch s {
		case Current.Ledger():
			return Current, nil
		case Validated.Ledger():
			return Validated, nil
		case Closed.Ledger():
			return Closed, nil
		}
		if idx, err := strconv.ParseUint(s, 10, 32); err == nil {
			return LedgerIndex(idx), nil
		}
		return nil, fmt.Errorf("%w: %q", ErrInvalidLedgerSpecifier, s)
	default:
		var i LedgerIndex
		if err := json.Unmarshal(trimmed, &i); err != nil {
			return nil, err
		}
		return i, nil
	}
}

// ValidateClioLedgerSpecifier checks that a Clio-only ledger_index specifier is nil,
// "validated", or a numeric ledger index (including decimal LedgerTitle strings).
// Clio rejects "current" and "closed" on Clio-only handlers such as nft_history and nfts_by_issuer.
func ValidateClioLedgerSpecifier(index LedgerSpecifier) error {
	if index == nil {
		return nil
	}
	var title string
	switch v := index.(type) {
	case LedgerIndex:
		return nil
	case *LedgerIndex:
		if v == nil {
			return fmt.Errorf("%w: nil", ErrUnsupportedClioLedgerSpecifier)
		}
		return nil
	case LedgerTitle:
		title = string(v)
	case *LedgerTitle:
		if v == nil {
			return fmt.Errorf("%w: nil", ErrUnsupportedClioLedgerSpecifier)
		}
		title = string(*v)
	default:
		title = index.Ledger()
	}
	if title == Validated.Ledger() {
		return nil
	}
	if _, err := strconv.ParseUint(title, 10, 32); err == nil {
		return nil
	}
	return fmt.Errorf("%w: %q", ErrUnsupportedClioLedgerSpecifier, title)
}

// ValidateLedgerRange validates ledger_index_min / ledger_index_max ordering and optional
// exclusivity with point ledger selectors (ledger_hash / ledger_index).
// Negative bounds (such as -1) represent server defaults and are excluded from concrete order
// and point+range conflict checks so Clio's -1 normalization is preserved.
func ValidateLedgerRange(hash LedgerHash, index LedgerSpecifier, minIndex, maxIndex int, allowPointWithRange bool) error {
	if minIndex > 0 && maxIndex > 0 && minIndex > maxIndex {
		return ErrInvalidLedgerRange
	}
	hasPoint := hash != "" || index != nil
	hasEffectiveRange := minIndex > 0 || maxIndex > 0
	if !allowPointWithRange && hasPoint && hasEffectiveRange {
		return ErrLedgerSelectorAndRange
	}
	return nil
}

// LedgerIndex represents a numeric index of a ledger.
type LedgerIndex uint32

// Ledger returns the LedgerIndex as a decimal string.
func (l LedgerIndex) Ledger() string {
	return strconv.FormatUint(uint64(l), 10)
}

// Uint32 returns the LedgerIndex as a uint32.
func (l LedgerIndex) Uint32() uint32 {
	return uint32(l)
}

// Int returns the LedgerIndex as an int.
func (l LedgerIndex) Int() int {
	return int(l)
}

// LedgerTitle represents a named ledger specifier like "current", "validated", or "closed".
type LedgerTitle string

// Named ledger specifiers.
const (
	// Current is the current open ledger.
	Current LedgerTitle = "current"
	// Validated is the most recently validated ledger.
	Validated LedgerTitle = "validated"
	// Closed is the most recently closed ledger.
	Closed LedgerTitle = "closed"
)

// Ledger returns the LedgerTitle as a string.
func (l LedgerTitle) Ledger() string {
	return string(l)
}

// LedgerHash represents the hash of a ledger.
type LedgerHash string
