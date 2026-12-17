package types

// MPTIssuanceID represents an MPT issuance ID.
type MPTIssuanceID string

// String returns the MPT issuance identifier.
func (mpt *MPTIssuanceID) String() string {
	return string(*mpt)
}
