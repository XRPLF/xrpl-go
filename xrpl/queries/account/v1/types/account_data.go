//revive:disable:var-naming
package types

import (
	"encoding/json"

	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
)

// AccountData represents an account's root ledger fields along with any
// signer lists associated with that account.
type AccountData struct {
	ledger.AccountRoot
	SignerLists []ledger.SignerList `json:"signer_lists,omitempty"`
}

// UnmarshalJSON decodes embedded AccountRoot fields alongside signer_lists for both
// encoding/json and mapstructure DecodeResultInto callers.
func (a *AccountData) UnmarshalJSON(data []byte) error {
	var root ledger.AccountRoot
	if err := json.Unmarshal(data, &root); err != nil {
		return err
	}
	var extra struct {
		SignerLists []ledger.SignerList `json:"signer_lists,omitempty"`
	}
	if err := json.Unmarshal(data, &extra); err != nil {
		return err
	}
	a.AccountRoot = root
	a.SignerLists = extra.SignerLists
	return nil
}
