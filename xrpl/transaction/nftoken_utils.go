package transaction

import (
	"encoding/binary"
	"fmt"

	addresscodec "github.com/XRPLF/xrpl-go/address-codec"
	binarycodec "github.com/XRPLF/xrpl-go/binary-codec"
	"github.com/XRPLF/xrpl-go/pkg/hexutil"
	"github.com/XRPLF/xrpl-go/pkg/typecheck"
	"github.com/XRPLF/xrpl-go/xrpl/ledger-entry-types"
	"github.com/XRPLF/xrpl-go/xrpl/transaction/types"
)

const (
	nftokenIDByteLen       = 32
	nftokenTaxonMultiplier = 384160001
	nftokenTaxonIncrement  = 2459
)

// NFTokenIDInfo contains the fields decoded from an XLS-20 NFTokenID.
type NFTokenIDInfo struct {
	NFTokenID      string
	Flags          uint16
	TransferFee    uint16
	Issuer         types.Address
	Taxon          uint32
	ScrambledTaxon uint32
	Sequence       uint32
}

// ParseNFTokenID parses a 64-character hexadecimal NFTokenID into its constituent fields,
// including the unscrambled taxon (per XLS-20 / xrpld cipheredTaxon).
func ParseNFTokenID(nftokenID string) (NFTokenIDInfo, error) {
	raw, err := hexutil.DecodeFixedHex(nftokenID, nftokenIDByteLen)
	if err != nil {
		return NFTokenIDInfo{}, fmt.Errorf("%w: %w", ErrInvalidNFTokenID, err)
	}

	flags := binary.BigEndian.Uint16(raw[0:2])
	transferFee := binary.BigEndian.Uint16(raw[2:4])

	issuer, err := addresscodec.EncodeAccountIDToClassicAddress(raw[4:24])
	if err != nil {
		return NFTokenIDInfo{}, fmt.Errorf("%w: %w", ErrInvalidNFTokenID, err)
	}

	scrambledTaxon := binary.BigEndian.Uint32(raw[24:28])
	sequence := binary.BigEndian.Uint32(raw[28:32])

	return NFTokenIDInfo{
		NFTokenID:      nftokenID,
		Flags:          flags,
		TransferFee:    transferFee,
		Issuer:         types.Address(issuer),
		Taxon:          unscrambleNFTokenTaxon(scrambledTaxon, sequence),
		ScrambledTaxon: scrambledTaxon,
		Sequence:       sequence,
	}, nil
}

// unscrambleNFTokenTaxon reverses the XLS-20 LCG XOR scramble (mod 2^32 via uint32 arithmetic).
func unscrambleNFTokenTaxon(taxon, sequence uint32) uint32 {
	scramble := nftokenTaxonMultiplier*sequence + nftokenTaxonIncrement
	return taxon ^ scramble
}

// GetNFTokenID extracts the newly minted NFTokenID from NFTokenMint transaction metadata.
// It inspects CreatedNode, ModifiedNode, and DeletedNode NFTokenPage entries in AffectedNodes
// and returns the unique valid 32-byte NFTokenID present in final/new fields that did not exist
// in previous (or deleted) fields, comparing normalized uppercase hexadecimal IDs.
// Matching xrpld's NFTokenID extraction, it returns ErrNFTokenIDNotFound if zero or more than one
// distinct new NFTokenID is found.
func GetNFTokenID(meta *TxObjMeta) (string, error) {
	if meta == nil || meta.AffectedNodes == nil {
		return "", ErrInvalidNFTokenMintMeta
	}
	if meta.TransactionResult != "" && meta.TransactionResult != "tesSUCCESS" {
		return "", ErrNFTokenIDNotFound
	}

	previousTokenIDs := make(map[string]struct{})
	var finalTokenIDs []string
	addPrevious := func(id string) { previousTokenIDs[id] = struct{}{} }
	addFinal := func(id string) { finalTokenIDs = append(finalTokenIDs, id) }

	for _, node := range meta.AffectedNodes {
		switch {
		case node.CreatedNode != nil && node.CreatedNode.LedgerEntryType == ledger.NFTokenPageEntry:
			forEachNFTokenID(node.CreatedNode.NewFields["NFTokens"], addFinal)
		case node.ModifiedNode != nil && node.ModifiedNode.LedgerEntryType == ledger.NFTokenPageEntry:
			// Skip pages whose link pointers changed without modifying NFTokens.
			if node.ModifiedNode.PreviousFields["NFTokens"] == nil {
				continue
			}
			forEachNFTokenID(node.ModifiedNode.PreviousFields["NFTokens"], addPrevious)
			forEachNFTokenID(node.ModifiedNode.FinalFields["NFTokens"], addFinal)
		case node.DeletedNode != nil && node.DeletedNode.LedgerEntryType == ledger.NFTokenPageEntry:
			// Tokens on a deleted page existed before the transaction (for example,
			// during an NFTokenBurn page merge into a surviving page).
			forEachNFTokenID(node.DeletedNode.PreviousFields["NFTokens"], addPrevious)
			forEachNFTokenID(node.DeletedNode.FinalFields["NFTokens"], addPrevious)
		}
	}

	var mintedID string
	for _, id := range finalTokenIDs {
		if _, existed := previousTokenIDs[id]; existed {
			continue
		}
		if mintedID == "" {
			mintedID = id
		} else if mintedID != id {
			return "", ErrNFTokenIDNotFound
		}
	}
	if mintedID == "" {
		return "", ErrNFTokenIDNotFound
	}

	return mintedID, nil
}

// GetNFTokenIDFromBlob decodes a binary hexadecimal transaction metadata blob and extracts
// the newly minted NFTokenID using GetNFTokenID.
// The decoded metadata must contain AffectedNodes, TransactionIndex, and TransactionResult,
// and TransactionResult must be "tesSUCCESS".
func GetNFTokenIDFromBlob(metaBlob string) (string, error) {
	decoded, err := binarycodec.Decode(metaBlob)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidNFTokenMintMeta, err)
	}
	rawNodes, ok := decoded["AffectedNodes"].([]any)
	if !ok {
		return "", ErrInvalidNFTokenMintMeta
	}
	if _, ok := decoded["TransactionIndex"]; !ok {
		return "", ErrInvalidNFTokenMintMeta
	}
	txResult, ok := typecheck.ToString(decoded["TransactionResult"])
	if !ok || txResult == "" {
		return "", ErrInvalidNFTokenMintMeta
	}

	nodes, err := decodeNFTokenPageNodes(rawNodes)
	if err != nil {
		return "", err
	}

	return GetNFTokenID(&TxObjMeta{
		AffectedNodes:     nodes,
		TransactionResult: txResult,
	})
}

func decodeNFTokenPageNodes(rawNodes []any) ([]AffectedNode, error) {
	nodes := make([]AffectedNode, 0, len(rawNodes))
	for _, rawNode := range rawNodes {
		wrapper, ok := rawNode.(map[string]any)
		if !ok {
			return nil, ErrInvalidNFTokenMintMeta
		}

		for _, kind := range []string{"CreatedNode", "ModifiedNode", "DeletedNode"} {
			rawBody := wrapper[kind]
			if rawBody == nil {
				continue
			}
			body, ok := rawBody.(map[string]any)
			if !ok {
				return nil, ErrInvalidNFTokenMintMeta
			}
			entryType, _ := typecheck.ToString(body["LedgerEntryType"])
			if ledger.EntryType(entryType) != ledger.NFTokenPageEntry {
				break
			}
			prevFields, _ := body["PreviousFields"].(map[string]any)
			finalFields, _ := body["FinalFields"].(map[string]any)
			switch kind {
			case "CreatedNode":
				newFields, _ := body["NewFields"].(map[string]any)
				nodes = append(nodes, AffectedNode{
					CreatedNode: &CreatedNode{
						LedgerEntryType: ledger.NFTokenPageEntry,
						NewFields:       ledger.FlatLedgerObject(newFields),
					},
				})
			case "ModifiedNode":
				nodes = append(nodes, AffectedNode{
					ModifiedNode: &ModifiedNode{
						LedgerEntryType: ledger.NFTokenPageEntry,
						PreviousFields:  ledger.FlatLedgerObject(prevFields),
						FinalFields:     ledger.FlatLedgerObject(finalFields),
					},
				})
			case "DeletedNode":
				nodes = append(nodes, AffectedNode{
					DeletedNode: &DeletedNode{
						LedgerEntryType: ledger.NFTokenPageEntry,
						PreviousFields:  ledger.FlatLedgerObject(prevFields),
						FinalFields:     ledger.FlatLedgerObject(finalFields),
					},
				})
			}
			break
		}
	}
	return nodes, nil
}

func forEachNFTokenID(raw any, visit func(string)) {
	switch items := raw.(type) {
	case []any:
		for _, item := range items {
			switch v := item.(type) {
			case ledger.NFToken:
				visitValidNFTokenID(string(v.NFTokenID), visit)
			case ledger.NFTokenWrapper:
				visitValidNFTokenID(string(v.NFToken.NFTokenID), visit)
			default:
				if wrapper, ok := asObjectMap(v); ok {
					visitNFTokenWrapper(wrapper, visit)
				}
			}
		}
	case []map[string]any:
		for _, wrapper := range items {
			visitNFTokenWrapper(wrapper, visit)
		}
	case []ledger.FlatLedgerObject:
		for _, wrapper := range items {
			visitNFTokenWrapper(wrapper, visit)
		}
	case []ledger.NFToken:
		for _, token := range items {
			visitValidNFTokenID(string(token.NFTokenID), visit)
		}
	case []ledger.NFTokenWrapper:
		for _, wrapper := range items {
			visitValidNFTokenID(string(wrapper.NFToken.NFTokenID), visit)
		}
	}
}

func visitNFTokenWrapper(wrapper map[string]any, visit func(string)) {
	token, ok := asObjectMap(wrapper["NFToken"])
	if !ok {
		return
	}
	id, ok := typecheck.ToString(token["NFTokenID"])
	if !ok {
		return
	}
	visitValidNFTokenID(id, visit)
}

func visitValidNFTokenID(id string, visit func(string)) {
	decoded, err := hexutil.DecodeFixedHex(id, nftokenIDByteLen)
	if err != nil {
		return
	}
	visit(hexutil.EncodeToUpperHex(decoded))
}

func asObjectMap(raw any) (map[string]any, bool) {
	switch m := raw.(type) {
	case map[string]any:
		return m, true
	case ledger.FlatLedgerObject:
		return m, true
	default:
		return nil, false
	}
}
