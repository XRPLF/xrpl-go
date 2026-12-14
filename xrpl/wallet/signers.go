package wallet

import (
	"bytes"
	"fmt"
	"slices"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/xrpl"
	"github.com/XRPLF/xrpl-go/xrpl/transaction"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

type accountID = [addresscodec.AccountAddressLength]byte

func decodeSignerAddress(address string) (addresscodec.DecodedAddress, error) {
	return decodeTaglessNonZeroAddress(address, xrpl.ErrInvalidSigner, transaction.ErrSignerAccountZero)
}

func decodeValidSigner(signer *types.Signer) (addresscodec.DecodedAddress, error) {
	decoded, err := decodeSignerAddress(signer.SignerData.Account.String())
	if err != nil {
		return addresscodec.DecodedAddress{}, err
	}
	if signer.SignerData.SigningPubKey == "" || signer.SignerData.TxnSignature == "" {
		return addresscodec.DecodedAddress{}, fmt.Errorf("signer %s: %w", decoded.Classic, xrpl.ErrInvalidSigner)
	}
	return decoded, nil
}

func sortedAccountIDs[V any](m map[accountID]V) []accountID {
	if len(m) == 0 {
		return nil
	}
	ids := make([]accountID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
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

func (s *signerSet) add(signer *types.Signer) error {
	decoded, err := decodeValidSigner(signer)
	if err != nil {
		return err
	}
	s.insert(decoded, signer)
	return nil
}

func (s *signerSet) insert(decoded addresscodec.DecodedAddress, signer *types.Signer) {
	if s.signers == nil {
		s.signers = make(map[accountID]types.Signer)
	}
	if _, seen := s.signers[decoded.AccountID]; seen {
		return
	}
	normalized := *signer
	normalized.SignerData.Account = types.Address(decoded.Classic)
	s.signers[decoded.AccountID] = normalized
}

func (s *signerSet) sorted() []types.Signer {
	ids := sortedAccountIDs(s.signers)
	if len(ids) == 0 {
		return nil
	}
	result := make([]types.Signer, len(ids))
	for i, id := range ids {
		result[i] = s.signers[id]
	}
	return result
}
