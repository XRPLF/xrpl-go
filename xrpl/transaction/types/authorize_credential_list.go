//revive:disable:var-naming
package types

// AuthorizeCredentialList represents a list of AuthorizeCredential entries with validation and flattening.
type AuthorizeCredentialList []AuthorizeCredential

// Validate checks that the list is non-empty, within allowed size, has no canonical duplicates, and each credential is valid.
func (ac *AuthorizeCredentialList) Validate() error {
	if ac == nil {
		return ErrEmptyCredentials
	}
	return ValidateCredentialList(*ac, MaxAcceptedCredentials, func(c AuthorizeCredential) (Address, CredentialType) {
		return c.Credential.Issuer, c.Credential.CredentialType
	})
}

// Flatten returns a slice of maps representing each AuthorizeCredential in JSON-like format.
func (ac *AuthorizeCredentialList) Flatten() []map[string]any {
	acs := make([]map[string]any, len(*ac))
	for i, c := range *ac {
		acs[i] = c.Flatten()
	}
	return acs
}
