package hash

import (
	"bytes"
	"crypto/sha512"
	"encoding/binary"
	"fmt"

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

	return hashLedgerSpaceHex(ledgerSpaceAccountRoot, accountID), nil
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

	return hashLedgerSpaceHex(ledgerSpaceRippleState, low, high, currencyBytes), nil
}

func hashAccountSequence(space byte, address string, sequence uint32) (string, error) {
	_, accountID, err := addresscodec.DecodeClassicAddressToAccountID(address)
	if err != nil {
		return "", fmt.Errorf("failed to decode address: %w", err)
	}

	var seqBytes [4]byte
	binary.BigEndian.PutUint32(seqBytes[:], sequence)
	return hashLedgerSpaceHex(space, accountID, seqBytes[:]), nil
}

func hashLedgerSpace(space byte, parts ...[]byte) [shamapHashByteLen]byte {
	h := sha512.New()
	_, _ = h.Write([]byte{0x00, space})
	for _, part := range parts {
		_, _ = h.Write(part)
	}
	var full [sha512.Size]byte
	h.Sum(full[:0])
	return [shamapHashByteLen]byte(full[:shamapHashByteLen])
}

func hashLedgerSpaceHex(space byte, parts ...[]byte) string {
	sum := hashLedgerSpace(space, parts...)
	return hexutil.EncodeToUpperHex(sum[:])
}

func encodeTrustlineCurrency(currency string) ([]byte, error) {
	currencyBytes, err := bctypes.EncodeIssuedCurrencyCode(currency)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidCurrencyCode, err)
	}
	if bytes.Equal(currencyBytes, bctypes.XRPBytes) {
		return nil, fmt.Errorf("%w: %w", ErrInvalidCurrencyCode, bctypes.ErrInvalidCurrency)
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
// loanBrokerID is the 64-character hex-encoded LoanBrokerID (Hash256, 32 bytes) of the associated LoanBroker object.
// loanSequence is the sequence number of the Loan.
// Returns the computed hash of the Loan object.
func Loan(loanBrokerID string, loanSequence uint32) (string, error) {
	brokerIDBytes, err := hexutil.DecodeFixedHex(loanBrokerID, shamapHashByteLen)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidHex, err)
	}

	var seqBytes [4]byte
	binary.BigEndian.PutUint32(seqBytes[:], loanSequence)
	return hashLedgerSpaceHex(ledgerSpaceLoan, brokerIDBytes, seqBytes[:]), nil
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

	return hashLedgerSpaceHex(ledgerSpaceMPToken, issuanceKeyBytes[:], accountID), nil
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

	return hashLedgerSpace(ledgerSpaceMPTokenIssuance, issuanceIDBytes), nil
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

	var seqBytes [4]byte
	binary.BigEndian.PutUint32(seqBytes[:], sequence)
	return hashLedgerSpaceHex(ledgerSpacePaymentChannel, sourceID, destID, seqBytes[:]), nil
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
