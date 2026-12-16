package types

// BatchID represents a batch ID.
type BatchID string

// String returns the Batch identifier.
func (b *BatchID) String() string {
	return string(*b)
}
