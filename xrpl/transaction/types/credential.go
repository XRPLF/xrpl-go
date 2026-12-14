//revive:disable:var-naming
package types

import (
	"fmt"
	"strings"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
)

const (
	// MaxCredentialsArraySize is the maximum number of credentials allowed in a DepositPreauth credential list
	// (kMaxCredentialsArraySize in rippled Protocol.h).
	MaxCredentialsArraySize int = 8
	// MaxAcceptedCredentials is the maximum number of accepted credentials in a PermissionedDomainSet
	// (maxPermissionedDomainCredentialsArraySize in rippled Protocol.h).
	MaxAcceptedCredentials int = 10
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
		return credentialKey{}, fmt.Errorf("%w: %w", ErrInvalidCredentialIssuer, err)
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
func ValidateCredentialList[T any](items []T, maxCount int, extract func(T) (Address, CredentialType)) error {
	if maxCount <= 0 {
		return ErrInvalidCredentialCount
	}
	if extract == nil {
		return ErrNilCredentialExtractor
	}
	if len(items) == 0 {
		return ErrEmptyCredentials
	}
	if len(items) > maxCount {
		return fmt.Errorf("%w: at most %d credentials are allowed", ErrInvalidCredentialCount, maxCount)
	}
	seen := make(map[credentialKey]struct{}, len(items))
	for i, item := range items {
		issuer, credType := extract(item)
		key, err := validateCredential(issuer, credType)
		if err != nil {
			return fmt.Errorf("credential %d: %w", i, err)
		}
		if _, exists := seen[key]; exists {
			return fmt.Errorf("credential %d: %w", i, ErrDuplicateCredentials)
		}
		seen[key] = struct{}{}
	}
	return nil
}
