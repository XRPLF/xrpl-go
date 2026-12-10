package wallet

import (
	"encoding/hex"
	"fmt"
	"strconv"

	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/keypairs"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/currency"
)

// AuthorizeChannel returns a signature authorizing the redemption of a specific
// amount of XRP from a payment channel.
//
// channelID identifies the payment channel.
// amount is the amount to redeem, expressed in drops, and must be a whole number
// between 0 and currency.MaxNativeDrops inclusive.
//
// Returns the signature or an error if the signature cannot be created.
func AuthorizeChannel(channelID, amount string, wallet Wallet) (string, error) {
	payload, err := encodePaymentChannelClaim(channelID, amount)
	if err != nil {
		return "", err
	}
	signedData, err := keypairs.Sign(string(payload), wallet.PrivateKey)
	if err != nil {
		return "", err
	}
	return signedData, nil
}

// VerifyPaymentChannelClaim verifies a payment channel claim signature offline
// against the channel ID, amount in drops, and hex-encoded public key
// (Ed25519 or compressed secp256k1).
//
// amount must be a whole number of drops between 0 and currency.MaxNativeDrops inclusive.
// Returns (true, nil) when the signature is valid, (false, nil) when a non-empty hex
// signature fails signature decoding or cryptographic verification (matching xrpld's
// channel_verify), or (false, err) when channelID, amount, signature hex, or publicKey
// format is invalid.
func VerifyPaymentChannelClaim(channelID, amount, signature, publicKey string) (bool, error) {
	payload, err := encodePaymentChannelClaim(channelID, amount)
	if err != nil {
		return false, err
	}
	if !typecheck.IsHexBlob(signature) {
		return false, ErrInvalidPaymentChannelClaimSignature
	}
	return keypairs.Validate(string(payload), publicKey, signature)
}

func encodePaymentChannelClaim(channelID, amount string) ([]byte, error) {
	if err := validateClaimAmountDrops(amount); err != nil {
		return nil, err
	}
	encodedData, err := binarycodec.EncodeForSigningClaim(map[string]any{
		"Channel": channelID,
		"Amount":  amount,
	})
	if err != nil {
		return nil, err
	}
	return hex.DecodeString(encodedData)
}

func validateClaimAmountDrops(amount string) error {
	if amount == "" {
		return fmt.Errorf("%w: amount must not be empty", ErrInvalidPaymentChannelClaimAmount)
	}
	for i := range len(amount) {
		if amount[i] < '0' || amount[i] > '9' {
			return fmt.Errorf("%w: got %q", ErrInvalidPaymentChannelClaimAmount, amount)
		}
	}
	drops, err := strconv.ParseUint(amount, 10, 64)
	if err != nil || drops > currency.MaxNativeDrops {
		return fmt.Errorf("%w: got %q", ErrInvalidPaymentChannelClaimAmount, amount)
	}
	return nil
}
