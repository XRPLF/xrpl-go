package hash

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	bctypes "github.com/XRPLF/xrpl-go/binary-codec/types"
	"github.com/XRPLF/xrpl-go/pkg/crypto"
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

	payload := make([]byte, 2+len(accountID))
	payload[0] = 0x00
	payload[1] = ledgerSpaceAccountRoot
	copy(payload[2:], accountID)

	return EncodeToHashString(payload), nil
}

// SignerList computes the ledger entry index hash of a SignerList object.
// The hash is computed as SHA-512Half(0x0053 + accountID + signerListID).
// If signerListID is omitted, it defaults to 0. Passing more than one ID returns ErrTooManySignerListIDs.
func SignerList(address string, signerListID ...uint32) (string, error) {
	if len(signerListID) > 1 {
		return "", ErrTooManySignerListIDs
	}

	var listID uint32
	if len(signerListID) == 1 {
		listID = signerListID[0]
	}

	return hashAccountSequence(ledgerSpaceSignerList, address, listID)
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

	currencyBytes, err := encodeTrustlineCurrency(currency)
	if err != nil {
		return "", err
	}

	low, high := id1, id2
	if bytes.Compare(id1, id2) > 0 {
		low, high = id2, id1
	}

	payload := make([]byte, 2+len(low)+len(high)+len(currencyBytes))
	payload[0] = 0x00
	payload[1] = ledgerSpaceRippleState
	offset := 2
	offset += copy(payload[offset:], low)
	offset += copy(payload[offset:], high)
	copy(payload[offset:], currencyBytes)

	return EncodeToHashString(payload), nil
}

func hashAccountSequence(space byte, address string, sequence uint32) (string, error) {
	_, accountID, err := addresscodec.DecodeClassicAddressToAccountID(address)
	if err != nil {
		return "", fmt.Errorf("failed to decode address: %w", err)
	}

	payload := make([]byte, 2+len(accountID)+4)
	payload[0] = 0x00
	payload[1] = space
	copy(payload[2:], accountID)
	binary.BigEndian.PutUint32(payload[2+len(accountID):], sequence)

	return EncodeToHashString(payload), nil
}

func encodeTrustlineCurrency(currency string) ([]byte, error) {
	if strings.HasPrefix(currency, "0x") {
		return nil, ErrInvalidCurrencyCode
	}
	currencyBytes, err := bctypes.EncodeIssuedCurrencyCode(currency)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidCurrencyCode, err)
	}
	if bytes.Equal(currencyBytes, bctypes.XRPBytes) {
		return nil, ErrInvalidCurrencyCode
	}
	return currencyBytes, nil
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
// loanBrokerID is the LoanBrokerID of the associated LoanBroker object.
// loanSequence is the sequence number of the Loan.
// Returns the computed hash of the Loan object.
func Loan(loanBrokerID string, loanSequence uint32) (string, error) {
	brokerIDBytes, err := hex.DecodeString(loanBrokerID)
	if err != nil {
		return "", fmt.Errorf("failed to decode hex payload: %w", err)
	}

	payload := make([]byte, 2+len(brokerIDBytes)+4)
	payload[0] = 0x00
	payload[1] = ledgerSpaceLoan
	copy(payload[2:], brokerIDBytes)
	binary.BigEndian.PutUint32(payload[2+len(brokerIDBytes):], loanSequence)

	return EncodeToHashString(payload), nil
}

// EncodeToHashString computes SHA-512Half of the given bytes and returns it as an uppercase hex string.
func EncodeToHashString(bytes []byte) string {
	return hexutil.EncodeToUpperHex(crypto.Sha512Half(bytes))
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

	payload := make([]byte, 2+len(issuanceKeyBytes)+len(accountID))
	payload[0] = 0x00
	payload[1] = ledgerSpaceMPToken
	offset := 2
	offset += copy(payload[offset:], issuanceKeyBytes)
	copy(payload[offset:], accountID)

	return EncodeToHashString(payload), nil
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

	return hexutil.EncodeToUpperHex(keyBytes), nil
}

func mptokenIssuanceBytes(issuanceIDHex string) ([]byte, error) {
	if len(issuanceIDHex) != 48 {
		return nil, fmt.Errorf("%w, got %d", ErrInvalidMPTokenIssuanceID, len(issuanceIDHex))
	}

	issuanceIDBytes, err := hex.DecodeString(issuanceIDHex)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidMPTokenIssuanceID, err)
	}

	payload := make([]byte, 2+len(issuanceIDBytes))
	payload[0] = 0x00
	payload[1] = ledgerSpaceMPTokenIssuance
	copy(payload[2:], issuanceIDBytes)

	return crypto.Sha512Half(payload), nil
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

	payload := make([]byte, 2+len(sourceID)+len(destID)+4)
	payload[0] = 0x00
	payload[1] = ledgerSpacePaymentChannel
	offset := 2
	offset += copy(payload[offset:], sourceID)
	offset += copy(payload[offset:], destID)
	binary.BigEndian.PutUint32(payload[offset:], sequence)

	return EncodeToHashString(payload), nil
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
