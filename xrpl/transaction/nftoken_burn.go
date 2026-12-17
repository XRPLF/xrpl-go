package transaction

import (
	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

// NFTokenBurn removes a token from its owner's NFTokenPage.
//
// The owner can always burn the token. If the issuer set [TfBurnable],
// the issuer or its authorized minter can also burn it.
//
// Example:
//
//	{
//		"TransactionType": "NFTokenBurn",
//		"Account": "rNCFjv8Ek5oDrNiMJ3pw6eLLFtMjZLJnf2",
//		"Owner": "rvYAfWj5gh67oV6fW32ZzP3Aw4Eubs59B",
//		"Fee": "10",
//		"NFTokenID": "000B013A95F14B0044F78A264E41713C64B5F89242540EE208C3098E00000D65"
//	  }
type NFTokenBurn struct {
	BaseTx
	// The NFToken to be removed by this transaction.
	NFTokenID types.NFTokenID
	// (Optional) The owner of the NFToken to burn. Only used if that owner is different than the account sending this transaction.
	// The issuer or authorized minter can use this field to burn NFTs that have the LsfBurnable flag enabled.
	Owner types.Address `json:",omitempty"`
}

// TxType returns the type of the transaction (NFTokenBurn).
func (*NFTokenBurn) TxType() TxType {
	return NFTokenBurnTx
}

// Flatten returns a map of the NFTokenBurn transaction fields.
func (n *NFTokenBurn) Flatten() FlatTransaction {
	flattened := n.BaseTx.Flatten()

	flattened["TransactionType"] = n.TxType().String()

	if n.Owner != "" {
		flattened["Owner"] = n.Owner.String()
	}

	if n.NFTokenID != "" {
		flattened["NFTokenID"] = n.NFTokenID.String()
	}

	return flattened
}

// Validate checks the validity of the NFTokenBurn fields.
func (n *NFTokenBurn) Validate() (bool, error) {
	ok, err := n.BaseTx.Validate()
	if err != nil || !ok {
		return false, err
	}

	// check owner is a valid xrpl address
	if n.Owner != "" && !addresscodec.IsValidAddress(n.Owner.String()) {
		return false, ErrInvalidOwner
	}

	if !IsHex256(n.NFTokenID.String()) {
		return false, ErrInvalidNFTokenID
	}

	return true, nil
}
