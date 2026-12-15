//revive:disable:var-naming
package common

import "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"

// ValidateBookAsset checks that a book-side asset selector does not combine
// mpt_issuance_id with currency or issuer, matching xrpld's book_offers and
// subscribe/unsubscribe rules.
func ValidateBookAsset(asset ledger.Asset) error {
	if asset.HasConflictingFields() {
		return ErrConflictingBookAsset
	}
	return nil
}
