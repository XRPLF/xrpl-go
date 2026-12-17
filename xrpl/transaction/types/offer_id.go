package types

// OfferID represents an offer ID.
type OfferID string

// String returns the offer identifier.
func (o *OfferID) String() string {
	return string(*o)
}
