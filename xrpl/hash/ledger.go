package hash

import (
	"bytes"
	"encoding/binary"
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
)

const (
	ledgerSpaceAccountRoot     byte = 'a' // 0x0061
	ledgerSpaceSignerList      byte = 'S' // 0x0053
	ledgerSpaceOffer           byte = 'o' // 0x006F
	ledgerSpaceEscrow          byte = 'u' // 0x0075
	ledgerSpaceRippleState     byte = 'r' // 0x0072
	ledgerSpaceVault           byte = 'V' // 0x0056
	ledgerSpaceLoanBroker      byte = 'l' // 0x006C
	ledgerSpaceLoan            byte = 'L' // 0x004C
	ledgerSpaceMPToken         byte = 't' // 0x0074
	ledgerSpaceMPTokenIssuance byte = '~' // 0x007E
	ledgerSpacePaymentChannel  byte = 'x' // 0x0078
)

// AccountRoot computes the ledger entry index hash of an AccountRoot object.
// The hash is computed as SHA-512Half(0x0061 + accountID).
func AccountRoot(address string) (string, error) {
	_, accountID, err := addresscodec.DecodeClassicAddressToAccountID(address)
	if err != nil {
		return "", fmt.Errorf("failed to decode address: %w", err)
	}

	sum := sha512Half([]byte{0x00, ledgerSpaceAccountRoot}, accountID)
	return hexutil.EncodeToUpperHex(sum[:]), nil
}

// SignerList computes the ledger entry index hash of a SignerList object.
// The hash is computed as SHA-512Half(0x0053 + accountID + 0x00000000), matching xrpld's keylet::signerList.
func SignerList(address string) (string, error) {
	return hashAccountSequence(ledgerSpaceSignerList, address, 0)
}

// Offer computes the ledger entry index hash of an Offer object.
// The hash is computed as SHA-512Half(0x006F + accountID + sequence).
func Offer(address string, sequence uint32) (string, error) {
	return hashAccountSequence(ledgerSpaceOffer, address, sequence)
}

// Escrow computes the ledger entry index hash of an Escrow object.
// The hash is computed as SHA-512Half(0x0075 + accountID + sequence).
func Escrow(address string, sequence uint32) (string, error) {
	return hashAccountSequence(ledgerSpaceEscrow, address, sequence)
}

// Trustline computes the ledger entry index hash of a RippleState (trustline) object.
// Account IDs are ordered canonically (low account ID first, high account ID second)
// so Trustline(a, b, c) and Trustline(b, a, c) always return the same hash.
// Returns ErrSameTrustlineAccounts if both addresses decode to the same account ID.
// currency must be either a 3-character standard currency code or a 40-character hexadecimal code.
func Trustline(address1, address2, currency string) (string, error) {
	_, id1, err := addresscodec.DecodeClassicAddressToAccountID(address1)
	if err != nil {
		return "", fmt.Errorf("failed to decode first address: %w", err)
	}

	_, id2, err := addresscodec.DecodeClassicAddressToAccountID(address2)
	if err != nil {
		return "", fmt.Errorf("failed to decode second address: %w", err)
	}

	if bytes.Equal(id1, id2) {
		return "", ErrSameTrustlineAccounts
	}

	currencyBytes, err := bctypes.EncodeIssuedCurrencyCode(currency)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidCurrencyCode, err)
	}

	low, high := id1, id2
	if bytes.Compare(id1, id2) > 0 {
		low, high = id2, id1
	}

	sum := sha512Half([]byte{0x00, ledgerSpaceRippleState}, low, high, currencyBytes)
	return hexutil.EncodeToUpperHex(sum[:]), nil
}

func hashAccountSequence(space byte, address string, sequence uint32) (string, error) {
	_, accountID, err := addresscodec.DecodeClassicAddressToAccountID(address)
	if err != nil {
		return "", fmt.Errorf("failed to decode address: %w", err)
	}

	seqBytes := uint32Bytes(sequence)
	sum := sha512Half([]byte{0x00, space}, accountID, seqBytes[:])
	return hexutil.EncodeToUpperHex(sum[:]), nil
}

// Vault computes the hash of a Vault ledger entry.
// The hash is computed as SHA-512Half(0x0056 + accountID + sequence).
//
// address is the account of the Vault Owner (Account submitting VaultCreate transaction).
// sequence is the sequence number of the Transaction that created the Vault object.
// Returns the computed hash of the Vault object.
func Vault(address string, sequence uint32) (string, error) {
	return hashAccountSequence(ledgerSpaceVault, address, sequence)
}

// LoanBroker computes the hash of a LoanBroker ledger entry.
// The hash is computed as SHA-512Half(0x006C + accountID + sequence).
//
// address is the account of the Lender (Account submitting LoanBrokerSet transaction, i.e. Lender).
// sequence is the sequence number of the Transaction that created the LoanBroker object.
// Returns the computed hash of the LoanBroker object.
func LoanBroker(address string, sequence uint32) (string, error) {
	return hashAccountSequence(ledgerSpaceLoanBroker, address, sequence)
}

// Loan computes the hash of a Loan ledger entry.
// The hash is computed as SHA-512Half(0x004C + loanBrokerID + loanSequence).
//
// loanBrokerID is the 64-character hex-encoded LoanBrokerID (Hash256, 32 bytes) of the associated LoanBroker object.
// loanSequence is the sequence number of the Loan.
// Returns the computed hash of the Loan object.
func Loan(loanBrokerID string, loanSequence uint32) (string, error) {
	brokerIDBytes, err := hexutil.DecodeFixedHex(loanBrokerID, shamapHashByteLen)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidHex, err)
	}

	seqBytes := uint32Bytes(loanSequence)
	sum := sha512Half([]byte{0x00, ledgerSpaceLoan}, brokerIDBytes, seqBytes[:])
	return hexutil.EncodeToUpperHex(sum[:]), nil
}

// EncodeToHashString computes SHA-512Half of the given bytes and returns it as an uppercase hex string.
func EncodeToHashString(bytes []byte) string {
	sum := sha512Half(bytes)
	return hexutil.EncodeToUpperHex(sum[:])
}

// MPToken computes the hash of an MPToken ledger entry.
// The hash is computed as SHA-512Half(0x0074 + MPTokenIssuance(issuanceIDHex) + holderAccountID).
//
// issuanceIDHex is the 48-character hex-encoded MPTokenIssuanceID (Hash192, 24 bytes).
// holder is the classic address of the MPToken holder.
// Returns the computed hash of the MPToken object.
func MPToken(issuanceIDHex string, holder string) (string, error) {
	issuanceKeyBytes, err := mptokenIssuanceBytes(issuanceIDHex)
	if err != nil {
		return "", fmt.Errorf("failed to compute issuance key: %w", err)
	}

	_, accountID, err := addresscodec.DecodeClassicAddressToAccountID(holder)
	if err != nil {
		return "", fmt.Errorf("failed to decode holder address: %w", err)
	}

	sum := sha512Half([]byte{0x00, ledgerSpaceMPToken}, issuanceKeyBytes[:], accountID)
	return hexutil.EncodeToUpperHex(sum[:]), nil
}

// MPTokenIssuance computes the hash of an MPTokenIssuance ledger entry.
// The hash is computed as SHA-512Half(0x007E + issuanceID).
//
// issuanceIDHex is the 48-character hex-encoded MPTokenIssuanceID (Hash192, 24 bytes).
// Returns the computed hash of the MPTokenIssuance object.
func MPTokenIssuance(issuanceIDHex string) (string, error) {
	keyBytes, err := mptokenIssuanceBytes(issuanceIDHex)
	if err != nil {
		return "", err
	}

	return hexutil.EncodeToUpperHex(keyBytes[:]), nil
}

func mptokenIssuanceBytes(issuanceIDHex string) ([shamapHashByteLen]byte, error) {
	issuanceIDBytes, err := hexutil.DecodeFixedHex(issuanceIDHex, 24)
	if err != nil {
		return [shamapHashByteLen]byte{}, fmt.Errorf("%w: %w", ErrInvalidMPTokenIssuanceID, err)
	}

	return sha512Half([]byte{0x00, ledgerSpaceMPTokenIssuance}, issuanceIDBytes), nil
}

// PaymentChannel computes the hash (channel ID) of a PaymentChannel ledger entry.
// The hash is computed as SHA-512Half(0x0078 + sourceAccountID + destAccountID + sequence).
//
// source is the source address of the payment channel.
// destination is the destination address of the payment channel.
// sequence is the sequence number of the PaymentChannelCreate transaction.
// Returns the computed channel ID.
func PaymentChannel(source, destination string, sequence uint32) (string, error) {
	_, sourceID, err := addresscodec.DecodeClassicAddressToAccountID(source)
	if err != nil {
		return "", fmt.Errorf("failed to decode source classic address: %w", err)
	}

	_, destID, err := addresscodec.DecodeClassicAddressToAccountID(destination)
	if err != nil {
		return "", fmt.Errorf("failed to decode destination classic address: %w", err)
	}

	seqBytes := uint32Bytes(sequence)
	sum := sha512Half([]byte{0x00, ledgerSpacePaymentChannel}, sourceID, destID, seqBytes[:])
	return hexutil.EncodeToUpperHex(sum[:]), nil
}

// MPTID computes the unique identifier for a Multi-Purpose Token (MPT).
// The ID is computed by concatenating the sequence number (as 8-char hex)
// and the account ID of the issuer.
//
// sequence is the sequence number of the MPTokenIssuance transaction.
// issuer is the account address that issued the token.
// Returns the computed MPT ID as an uppercase hexadecimal string.
func MPTID(sequence uint32, issuer string) (string, error) {
	_, accountID, err := addresscodec.DecodeClassicAddressToAccountID(issuer)
	if err != nil {
		return "", fmt.Errorf("failed to decode issuer classic address: %w", err)
	}

	payload := make([]byte, 4+len(accountID))
	binary.BigEndian.PutUint32(payload[:4], sequence)
	copy(payload[4:], accountID)
	return hexutil.EncodeToUpperHex(payload), nil
}
