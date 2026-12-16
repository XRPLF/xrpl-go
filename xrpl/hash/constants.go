// Package hash computes transaction IDs, signing digests, ledger-entry indexes,
// SHAMap roots and ledger hashes. [SignTx] and [SignTxBlob] compute hashes.
// They do not create or verify signatures.
package hash

import binarycodec "github.com/XRPLF/xrpl-go/binary-codec"

// Prefix for hashing functions.
//
// These prefixes are inserted before the source material used to
// generate various hashes. This is done to put each hash in its own
// "space." This way, two different types of objects with the
// same binary data will produce different hashes.
//
// Each prefix is a 4-byte value with the last byte set to zero
// and the first three bytes formed from the ASCII equivalent of
// some arbitrary string. For example "TXN".

const (
	// TransactionPrefix is the 4-byte prefix for hashing a transaction plus signature
	// to generate the transaction ID ('TXN').
	TransactionPrefix uint32 = 0x54584E00

	// TransactionNodePrefix is the 4-byte prefix for hashing a transaction plus metadata
	// in a transaction SHAMap leaf node ('SND').
	TransactionNodePrefix uint32 = 0x534E4400

	// InnerNodePrefix is the 4-byte prefix for hashing a SHAMap inner node ('MIN').
	InnerNodePrefix uint32 = 0x4D494E00

	// LeafNodePrefix is the 4-byte prefix for hashing an account-state SHAMap leaf node ('MLN').
	LeafNodePrefix uint32 = 0x4D4C4E00

	// TxSigningPrefix is the 4-byte prefix for hashing an unsigned transaction for single-signing ('STX').
	TxSigningPrefix uint32 = binarycodec.TxSigningPrefix

	// LedgerPrefix is the 4-byte prefix for hashing a ledger header ('LWR').
	LedgerPrefix uint32 = 0x4C575200
)
