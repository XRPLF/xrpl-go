// Package types models API v1 account data with embedded signer lists.
//
//revive:disable:var-naming
package types

import (
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/queries/internal/queryjson"
)

// AccountData represents an account's root ledger fields along with any
// signer lists associated with that account.
type AccountData struct {
	ledger.AccountRoot
	SignerLists []ledger.SignerList `json:"signer_lists,omitzero"`
}

// UnmarshalJSON decodes AccountData, flattening embedded AccountRoot fields alongside
// signer_lists consistently across encoding/json and client response decoding.
func (a *AccountData) UnmarshalJSON(data []byte) error {
	type fields AccountData
	var aux fields
	return queryjson.UnmarshalStruct(data, a, &aux, func() error {
		*a = AccountData(aux)
		return nil
	})
}
