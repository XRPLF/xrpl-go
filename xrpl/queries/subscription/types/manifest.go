// Package types contains data structures for subscription stream types.
//
//revive:disable:var-naming
package types

// ManifestStream represents a manifestReceived message emitted by the manifests
// subscription stream whenever the server receives a new validator manifest.
type ManifestStream struct {
	// The value manifestReceived indicates this is from the manifests stream.
	Type Type `json:"type"`
	// The base58-encoded master public key of the validator.
	MasterKey string `json:"master_key"`
	// (May be omitted) The base58-encoded ephemeral signing public key of the validator.
	SigningKey string `json:"signing_key,omitempty"`
	// The sequence number of this manifest.
	Seq uint32 `json:"seq"`
	// (May be omitted) The hexadecimal signature of this manifest signed by the ephemeral key.
	Signature string `json:"signature,omitempty"`
	// The hexadecimal signature of this manifest signed by the master key.
	MasterSignature string `json:"master_signature"`
	// (May be omitted) The domain name associated with this validator.
	Domain string `json:"domain,omitempty"`
	// The serialized manifest in hexadecimal format.
	Manifest string `json:"manifest,omitempty"`
}
