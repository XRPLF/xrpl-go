package transaction

import (
	"bytes"
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

type pathStepFields uint8

const (
	stepAccount pathStepFields = 1 << iota
	stepCurrency
	stepIssuer
	stepMPT
)

// PathStep represents a hop in a [Payment] path. For an MPT hop, specify
// MPTIssuanceID alone or with its matching classic Issuer. A bare Account
// or Issuer hop cannot follow an MPT hop.
type PathStep struct {
	Account       types.Address `json:"account,omitempty"`
	Currency      string        `json:"currency,omitempty"`
	Issuer        types.Address `json:"issuer,omitempty"`
	MPTIssuanceID string        `json:"mpt_issuance_id,omitempty"`
}

// Flatten returns a map representation of the PathStep.
func (p *PathStep) Flatten() map[string]any {
	flattened := make(map[string]any)

	if p.Account != "" {
		flattened["account"] = p.Account.String()
	}

	if p.Currency != "" {
		flattened["currency"] = p.Currency
	}

	if p.Issuer != "" {
		flattened["issuer"] = p.Issuer.String()
	}

	if p.MPTIssuanceID != "" {
		flattened["mpt_issuance_id"] = p.MPTIssuanceID
	}

	return flattened
}

func (p *PathStep) fields() pathStepFields {
	var fields pathStepFields
	if p.Account != "" {
		fields |= stepAccount
	}
	if p.Currency != "" {
		fields |= stepCurrency
	}
	if p.Issuer != "" {
		fields |= stepIssuer
	}
	if p.MPTIssuanceID != "" {
		fields |= stepMPT
	}
	return fields
}

// canFollowMPT reports whether this step can follow an MPT hop.
// MPTs cannot ripple, so a bare account or issuer hop is not allowed after an MPT hop (xrpld PaySteps.cpp).
func (p *PathStep) canFollowMPT() bool {
	fields := p.fields()
	return fields != stepAccount && fields != stepIssuer
}

func (p *PathStep) validate() error {
	// Valid path step field combinations:
	// - account
	// - currency
	// - issuer
	// - currency + issuer (currency is not native XRP)
	// - mpt_issuance_id (with a non-zero embedded issuer AccountID)
	// - mpt_issuance_id + classic issuer matching the embedded issuer
	// https://xrpl.org/docs/concepts/tokens/fungible-tokens/paths#path-specifications
	switch p.fields() {
	case stepAccount, stepCurrency, stepIssuer:
		return nil
	case stepCurrency | stepIssuer:
		if isNativeXRPCurrency(p.Currency) {
			return ErrInvalidPathStepCombination
		}
		return nil
	case stepMPT, stepMPT | stepIssuer:
		return p.validateMPT()
	default:
		return ErrInvalidPathStepCombination
	}
}

func (p *PathStep) validateMPT() error {
	issuerID, ok := mptIssuerAccountID(p.MPTIssuanceID)
	if !ok {
		return fmt.Errorf("%w: invalid MPT issuance ID", ErrInvalidPathStepCombination)
	}
	if addresscodec.IsZeroAccountID(issuerID) {
		return fmt.Errorf("%w: MPT issuance ID has zero issuer", ErrInvalidPathStepCombination)
	}
	if p.Issuer != "" {
		_, classicIssuerID, err := addresscodec.DecodeClassicAddressToAccountID(p.Issuer.String())
		if err != nil {
			return fmt.Errorf("%w: invalid MPT step issuer: %w", ErrInvalidPathStepCombination, err)
		}
		if !bytes.Equal(issuerID, classicIssuerID) {
			return fmt.Errorf("%w: MPT step issuer does not match embedded issuer", ErrInvalidPathStepCombination)
		}
	}
	return nil
}
