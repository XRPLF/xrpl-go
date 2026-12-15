//revive:disable:var-naming
package types

import "errors"

// ErrInvalidBookOffersRequest is returned when a BookOffersRequest receiver is nil.
var ErrInvalidBookOffersRequest = errors.New("book_offers: request is nil")
