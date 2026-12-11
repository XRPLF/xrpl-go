package wallet

import (
	"bytes"
	"fmt"
	"maps"
	"slices"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/xrpl"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

type accountID = [addresscodec.AccountAddressLength]byte

func decodeSignerAddress(address string) (addresscodec.DecodedAddress, error) {
	decoded, err := addresscodec.DecodeAddress(address)
	if err != nil {
		return addresscodec.DecodedAddress{}, fmt.Errorf("%w: %w", xrpl.ErrInvalidSigner, err)
	}

	if decoded.HasTag {
		return addresscodec.DecodedAddress{}, ErrAddressHasTag
	}

	if addresscodec.IsZeroAccountID(decoded.AccountID[:]) {
		return addresscodec.DecodedAddress{}, transaction.ErrSignerAccountZero
	}

	return decoded, nil
}

func sortedAccountIDs[V any](m map[accountID]V) []accountID {
	ids := slices.Collect(maps.Keys(m))
	slices.SortFunc(ids, func(a, b accountID) int {
		return bytes.Compare(a[:], b[:])
	})
	return ids
}

// signerSet collects Signer entries keyed by decoded AccountID with
// first-input-wins deduplication, canonical classic address normalization,
// and AccountID byte ordering.
type signerSet struct {
	signers map[accountID]types.Signer
}

func (s *signerSet) add(signer types.Signer) error {
	decoded, err := decodeSignerAddress(signer.SignerData.Account.String())
	if err != nil {
		return err
	}
	if signer.SignerData.SigningPubKey == "" || signer.SignerData.TxnSignature == "" {
		return fmt.Errorf("signer %s: %w", decoded.Classic, xrpl.ErrInvalidSigner)
	}
	if s.signers == nil {
		s.signers = make(map[accountID]types.Signer)
	}
	if _, seen := s.signers[decoded.AccountID]; seen {
		return nil
	}
	signer.SignerData.Account = types.Address(decoded.Classic)
	s.signers[decoded.AccountID] = signer
	return nil
}

func (s *signerSet) sorted() []types.Signer {
	ids := sortedAccountIDs(s.signers)
	result := make([]types.Signer, len(ids))
	for i, id := range ids {
		result[i] = s.signers[id]
	}
	return result
}
