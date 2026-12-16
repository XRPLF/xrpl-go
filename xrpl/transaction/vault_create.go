package transaction

import (
	"fmt"

	"github.com/XRPLF/xrpl-go/xrpl/flag"
	ledger "github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	// VaultCreateMaxDataLength is the maximum length in characters for the Data field (256 bytes = 512 hex chars).
	VaultCreateMaxDataLength = 512
	// VaultCreateMaxMPTokenMetadataLength is the maximum length in characters for the MPTokenMetadata field (1024 bytes = 2048 hex chars).
	VaultCreateMaxMPTokenMetadataLength = 2048
	// VaultCreateMaxScale is the maximum value for Scale.
	VaultCreateMaxScale = 18

	// TfVaultPrivate indicates that the Vault is private.
	TfVaultPrivate uint32 = 0x00010000
	// TfVaultShareNonTransferable indicates that the Vault shares are non-transferable.
	TfVaultShareNonTransferable uint32 = 0x00020000
)

// VaultCreate creates a new Vault object.
//
// ```json
//
//	{
//	  "TransactionType": "VaultCreate",
//	  "Account": "rNGHoQwNG753zyfDrib4qDvvswbrtmV8Es",
//	  "Asset": {
//	     "currency": "USD", "issuer": "rXJSJiZMxaLuH3kQBUV5DLipnYtrE6iVb"
//	  }
//	}
//
// ```
type VaultCreate struct {
	BaseTx
	// The asset (XRP, IOU or MPT) of the Vault.
	Asset ledger.Asset
	// Arbitrary metadata in even-length hex format up to 256 bytes (512 hex chars).
	// Nil omits the field; a non-nil pointer to "" is emitted by Flatten and rejected by Validate.
	Data *types.Data `json:",omitempty"`
	// The maximum asset amount that can be held in a vault (XRPL STNumber).
	AssetsMaximum *types.XRPLNumber `json:",omitempty"`
	// Should follow the XLS-89 standard (https://github.com/XRPLF/XRPL-Standards/tree/master/XLS-0089-multi-purpose-token-metadata-schema).
	// Use EncodeMPTokenMetadata/DecodeMPTokenMetadata utility functions to convert to/from a blob.
	// While adherence to the XLS-89 format is not mandatory, non-compliant metadata
	// may not be discoverable by ecosystem tools such as explorers and indexers.
	MPTokenMetadata *string `json:",omitempty"`
	// WithdrawalPolicy indicates the withdrawal strategy used by the Vault.
	// Omit this field to use the default. First come, first served is the only supported policy;
	// any other value fails Validate with ErrVaultCreateWithdrawalPolicyInvalid.
	WithdrawalPolicy *types.VaultWithdrawalPolicy `json:",omitempty"`
	// The PermissionedDomain object ID associated with the shares of this Vault.
	DomainID *string `json:",omitempty"`
	// The scaling factor for vault shares. Only applicable for IOU assets.
	// Valid values are between 0 and 18 inclusive. For XRP and MPT, this must not be provided.
	Scale *uint8 `json:",omitempty"`
	// VaultKind selects open-ended (0, the default) or closed-ended (1) operation.
	// Setting it or either date requires LendingProtocolV1_1.
	VaultKind *types.VaultKind `json:",omitempty"`
	// SubscriptionDate is the deposit cutoff, in seconds since the Ripple Epoch.
	SubscriptionDate *uint32 `json:",omitempty"`
	// RedemptionDate is when redemption starts, in seconds since the Ripple Epoch.
	RedemptionDate *uint32 `json:",omitempty"`
}

// TxType returns the TxType for VaultCreate transactions.
func (tx *VaultCreate) TxType() TxType {
	return VaultCreateTx
}

// SetVaultPrivateFlag sets the TfVaultPrivate flag, indicating that the Vault is private.
func (tx *VaultCreate) SetVaultPrivateFlag() {
	tx.Flags |= TfVaultPrivate
}

// SetVaultShareNonTransferableFlag sets the TfVaultShareNonTransferable flag, indicating that the Vault shares are non-transferable.
func (tx *VaultCreate) SetVaultShareNonTransferableFlag() {
	tx.Flags |= TfVaultShareNonTransferable
}

// Flatten returns a map representation of the VaultCreate transaction for JSON-RPC submission.
func (tx *VaultCreate) Flatten() FlatTransaction {
	flattened := tx.BaseTx.Flatten()

	flattened["TransactionType"] = tx.TxType().String()

	if tx.Asset != (ledger.Asset{}) {
		flattened["Asset"] = tx.Asset.Flatten()
	}

	if tx.Data != nil {
		flattened["Data"] = tx.Data.Value()
	}

	if tx.AssetsMaximum != nil {
		flattened["AssetsMaximum"] = tx.AssetsMaximum.String()
	}

	if tx.MPTokenMetadata != nil {
		flattened["MPTokenMetadata"] = *tx.MPTokenMetadata
	}

	if tx.WithdrawalPolicy != nil {
		flattened["WithdrawalPolicy"] = tx.WithdrawalPolicy.Value()
	}

	if tx.DomainID != nil {
		flattened["DomainID"] = *tx.DomainID
	}

	if tx.Scale != nil {
		flattened["Scale"] = *tx.Scale
	}

	if tx.VaultKind != nil {
		flattened["VaultKind"] = uint8(*tx.VaultKind)
	}
	if tx.SubscriptionDate != nil {
		flattened["SubscriptionDate"] = *tx.SubscriptionDate
	}
	if tx.RedemptionDate != nil {
		flattened["RedemptionDate"] = *tx.RedemptionDate
	}

	return flattened
}

// Validate checks VaultCreate transaction fields against xrpld preflight rules and returns false with an error if invalid.
// Any non-nil optional pointer field is emitted by Flatten and validated: Data must be a non-empty
// even-length hex blob of at most 256 bytes, and AssetsMaximum must be a non-negative XRPL STNumber
// representable by Asset.
func (tx *VaultCreate) Validate() (bool, error) {
	if ok, err := tx.BaseTx.Validate(); !ok {
		return false, err
	}

	if tx.Asset == (ledger.Asset{}) {
		return false, ErrVaultCreateAssetRequired
	}

	if ok, err := IsAsset(tx.Asset); !ok {
		return false, err
	}

	if tx.Data != nil {
		if !isHexBlobUpTo(tx.Data.Value(), VaultCreateMaxDataLength/2) {
			return false, ErrVaultCreateDataInvalid
		}
	}

	if tx.AssetsMaximum != nil {
		assetsMax, err := parseXRPLNumber(*tx.AssetsMaximum, ErrVaultCreateAssetsMaximumInvalid)
		if err != nil {
			return false, err
		}
		if assetsMax.Sign() < 0 {
			return false, ErrVaultCreateAssetsMaximumInvalid
		}
		if !isNumberRepresentableForAsset(tx.Asset, assetsMax) {
			return false, fmt.Errorf("%w: value is not representable for the vault asset", ErrVaultCreateAssetsMaximumInvalid)
		}
	}

	if tx.MPTokenMetadata != nil {
		if !isHexBlobUpTo(*tx.MPTokenMetadata, VaultCreateMaxMPTokenMetadataLength/2) {
			return false, ErrVaultCreateMPTokenMetadataInvalid
		}
	}

	if tx.WithdrawalPolicy != nil && !tx.WithdrawalPolicy.IsValid() {
		return false, fmt.Errorf("%w: got %d", ErrVaultCreateWithdrawalPolicyInvalid, *tx.WithdrawalPolicy)
	}

	if tx.Scale != nil {
		if *tx.Scale > VaultCreateMaxScale {
			return false, fmt.Errorf("%w: got %d", ErrVaultCreateScaleInvalid, *tx.Scale)
		}
		// Scale is only valid for IOU assets (not XRP or MPT)
		if tx.Asset.Kind() != ledger.AssetIOU {
			return false, ErrVaultCreateScaleRequiresIOU
		}
	}

	if tx.DomainID != nil {
		// DomainID requires the TfVaultPrivate flag
		if !flag.Contains(tx.Flags, TfVaultPrivate) {
			return false, ErrVaultCreateDomainIDRequiresPrivateFlag
		}
		if !IsNonZeroDomainID(*tx.DomainID) {
			return false, ErrVaultCreateDomainIDInvalid
		}
	}

	kind := types.VaultKindOpen
	if tx.VaultKind != nil {
		kind = *tx.VaultKind
	}
	switch kind {
	case types.VaultKindOpen:
		if tx.SubscriptionDate != nil || tx.RedemptionDate != nil {
			return false, ErrVaultCreateDatesRequireClosedKind
		}
	case types.VaultKindClosed:
		if tx.SubscriptionDate == nil || tx.RedemptionDate == nil {
			return false, ErrVaultCreateDatesRequired
		}
		// Check ordering first so subtraction cannot wrap around UInt32.
		if *tx.RedemptionDate < *tx.SubscriptionDate {
			return false, fmt.Errorf(
				"%w: redemption date %d precedes subscription date %d",
				ErrVaultCreateInvestmentPeriodInvalid,
				*tx.RedemptionDate,
				*tx.SubscriptionDate,
			)
		}
		period := *tx.RedemptionDate - *tx.SubscriptionDate
		if period < 180 || period >= 946708560 {
			return false, fmt.Errorf("%w: got %d seconds", ErrVaultCreateInvestmentPeriodInvalid, period)
		}
	default:
		return false, fmt.Errorf("%w: got %d", ErrVaultCreateKindInvalid, kind)
	}

	return true, nil
}
