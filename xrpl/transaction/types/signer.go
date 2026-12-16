//revive:disable:var-naming
package types

// MaxTransactionSigners is the protocol maximum number of Signers on a multisigned
// transaction or role signature (STTx.h maxMultiSigners).
const MaxTransactionSigners = 32

// Signer represents a transaction signer wrapper, containing signer data.
type Signer struct {
	SignerData SignerData `json:"Signer"`
}

// Flatten returns a JSON-like map for the Signer, embedding its SignerData.
func (s *Signer) Flatten() map[string]any {
	return map[string]any{
		"Signer": s.SignerData.Flatten(),
	}
}

// SignerData holds the account, signature, and public key fields for a signer.
type SignerData struct {
	Account       Address
	TxnSignature  string
	SigningPubKey string
}

// FlatSignerData is a flattened map representation of SignerData for JSON serialization.
type FlatSignerData map[string]any

// Flatten returns a map[string]any containing all three SignerData fields required by xrpld,
// including empty strings for unsigned simulation placeholders.
func (sd *SignerData) Flatten() map[string]any {
	return map[string]any{
		"Account":       sd.Account.String(),
		"TxnSignature":  sd.TxnSignature,
		"SigningPubKey": sd.SigningPubKey,
	}
}
