//revive:disable:var-naming
package types

import (
	"fmt"
	"strings"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
)

// Credential represents an XRPL credential, including the issuer address and credential type.
type Credential struct {
	// The issuer of the credential.
	Issuer Address
	// A hex-encoded value to identify the type of credential from the issuer.
	CredentialType CredentialType
}

// Flatten returns a map of the Credential fields for transaction encoding.
func (c Credential) Flatten() map[string]any {
	m := make(map[string]any)
	m["Issuer"] = c.Issuer.String()
	m["CredentialType"] = c.CredentialType.String()
	return m
}

type credentialKey struct {
	issuer         [addresscodec.AccountAddressLength]byte
	credentialType string
}

func validateCredential(issuer Address, credType CredentialType) (credentialKey, error) {
	decoded, err := addresscodec.DecodeAddress(issuer.String())
	if err != nil {
		return credentialKey{}, ErrInvalidCredentialIssuer
	}
	if addresscodec.IsZeroAccountID(decoded.AccountID[:]) {
		return credentialKey{}, ErrZeroCredentialIssuer
	}
	if decoded.HasTag {
		return credentialKey{}, ErrCredentialIssuerTagNotAllowed
	}
	if !credType.IsValid() {
		return credentialKey{}, ErrInvalidCredentialType
	}
	return credentialKey{
		issuer:         decoded.AccountID,
		credentialType: strings.ToUpper(credType.String()),
	}, nil
}

// ValidateCredentialList validates a list of (Issuer, CredentialType) pairs:
// non-empty, at most maxCount entries, each entry having a valid non-zero
// untagged issuer and valid hex CredentialType, and no canonical duplicates
// (comparing decoded AccountID and case-insensitive hex CredentialType).
func ValidateCredentialList(count, maxCount int, entry func(int) (Address, CredentialType)) error {
	if count < 0 || maxCount <= 0 {
		return ErrInvalidCredentialCount
	}
	if count == 0 {
		return ErrEmptyCredentials
	}
	if count > maxCount {
		return fmt.Errorf("%w: at most %d credentials are allowed", ErrInvalidCredentialCount, maxCount)
	}
	seen := make(map[credentialKey]struct{}, count)
	for i := range count {
		issuer, credType := entry(i)
		key, err := validateCredential(issuer, credType)
		if err != nil {
			return err
		}
		if _, exists := seen[key]; exists {
			return ErrDuplicateCredentials
		}
		seen[key] = struct{}{}
	}
	return nil
}
