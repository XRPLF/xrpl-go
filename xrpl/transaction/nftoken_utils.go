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
// The metadata must include AffectedNodes and TransactionResult, and TransactionResult must
// be "tesSUCCESS" (returning ErrInvalidNFTokenMintMeta if missing or ErrNFTokenIDNotFound
// for non-tesSUCCESS results).
// Matching xrpld's getNFTokenIDFromPage (NFTokenID.cpp), it inspects CreatedNode and ModifiedNode
// NFTokenPage entries in AffectedNodes and returns the unique valid 32-byte NFTokenID present in
// final/new fields that did not exist in previous fields, comparing normalized uppercase hexadecimal IDs.
// It requires a net growth of one distinct NFTokenID across the affected pages and returns
// ErrNFTokenIDNotFound otherwise.
func GetNFTokenID(meta *TxObjMeta) (string, error) {
	if meta == nil || meta.AffectedNodes == nil || meta.TransactionResult == "" {
		return "", ErrInvalidNFTokenMintMeta
	}
	if meta.TransactionResult != "tesSUCCESS" {
		return "", ErrNFTokenIDNotFound
	}

	var diff nftokenPageDiff
	for _, node := range normalizeNodes(meta.AffectedNodes) {
		if node.LedgerEntryType != ledger.NFTokenPageEntry {
			continue
		}
		switch node.NodeType {
		case "CreatedNode":
			diff.addFinal(node.NewFields["NFTokens"])
		case "ModifiedNode":
			diff.addModified(node.PreviousFields["NFTokens"], node.FinalFields["NFTokens"])
		}
	}

	return diff.mintedID()
}

// GetNFTokenIDFromBlob decodes a binary hexadecimal transaction metadata blob and extracts
// the newly minted NFTokenID.
// The decoded metadata must contain AffectedNodes, TransactionIndex, and TransactionResult,
// and TransactionResult must be "tesSUCCESS".
func GetNFTokenIDFromBlob(metaBlob string) (string, error) {
	decoded, err := binarycodec.Decode(metaBlob)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidNFTokenMintMeta, err)
	}
	meta, err := decodeTxObjMeta(decoded)
	if err != nil {
		return "", err
	}

	return GetNFTokenID(meta)
}

func decodeTxObjMeta(decoded map[string]any) (*TxObjMeta, error) {
	rawNodes, ok := decoded["AffectedNodes"].([]any)
	if !ok {
		return nil, ErrInvalidNFTokenMintMeta
	}
	if _, ok := decoded["TransactionIndex"]; !ok {
		return nil, ErrInvalidNFTokenMintMeta
	}
	txResult, ok := typecheck.ToString(decoded["TransactionResult"])
	if !ok || txResult == "" {
		return nil, ErrInvalidNFTokenMintMeta
	}

	nodes := make([]AffectedNode, 0, len(rawNodes))
	for i, rawNode := range rawNodes {
		wrapper, ok := rawNode.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: AffectedNodes[%d] must be an object", ErrInvalidNFTokenMintMeta, i)
		}

		var node AffectedNode
		for _, kind := range []string{"CreatedNode", "ModifiedNode", "DeletedNode"} {
			rawBody := wrapper[kind]
			if rawBody == nil {
				continue
			}
			body, ok := rawBody.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%w: AffectedNodes[%d].%s must be an object", ErrInvalidNFTokenMintMeta, i, kind)
			}
			entryType, _ := typecheck.ToString(body["LedgerEntryType"])
			ledgerIndex, _ := typecheck.ToString(body["LedgerIndex"])
			switch kind {
			case "CreatedNode":
				newFields, _ := body["NewFields"].(map[string]any)
				node.CreatedNode = &CreatedNode{
					LedgerEntryType: ledger.EntryType(entryType),
					LedgerIndex:     ledgerIndex,
					NewFields:       ledger.FlatLedgerObject(newFields),
				}
			case "ModifiedNode":
				prevFields, _ := body["PreviousFields"].(map[string]any)
				finalFields, _ := body["FinalFields"].(map[string]any)
				node.ModifiedNode = &ModifiedNode{
					LedgerEntryType: ledger.EntryType(entryType),
					LedgerIndex:     ledgerIndex,
					PreviousFields:  ledger.FlatLedgerObject(prevFields),
					FinalFields:     ledger.FlatLedgerObject(finalFields),
				}
			case "DeletedNode":
				prevFields, _ := body["PreviousFields"].(map[string]any)
				finalFields, _ := body["FinalFields"].(map[string]any)
				node.DeletedNode = &DeletedNode{
					LedgerEntryType: ledger.EntryType(entryType),
					LedgerIndex:     ledgerIndex,
					PreviousFields:  ledger.FlatLedgerObject(prevFields),
					FinalFields:     ledger.FlatLedgerObject(finalFields),
				}
			}
			break
		}
		nodes = append(nodes, node)
	}

	return &TxObjMeta{
		AffectedNodes:     nodes,
		TransactionResult: txResult,
	}, nil
}

type nftokenPageDiff struct {
	previous map[string]struct{}
	final    map[string]struct{}
}

func (d *nftokenPageDiff) addPrevious(raw any) {
	if d.previous == nil {
		d.previous = make(map[string]struct{})
	}
	forEachNFTokenID(raw, func(id string) { d.previous[id] = struct{}{} })
}

func (d *nftokenPageDiff) addFinal(raw any) {
	if d.final == nil {
		d.final = make(map[string]struct{})
	}
	forEachNFTokenID(raw, func(id string) { d.final[id] = struct{}{} })
}

// addModified records previous and final tokens from a modified NFTokenPage,
// skipping pages whose link pointers changed without modifying NFTokens.
func (d *nftokenPageDiff) addModified(prev, final any) {
	if prev == nil {
		return
	}
	d.addPrevious(prev)
	d.addFinal(final)
}

func (d *nftokenPageDiff) mintedID() (string, error) {
	if len(d.final) != len(d.previous)+1 {
		return "", ErrNFTokenIDNotFound
	}
	var mintedID string
	for id := range d.final {
		if _, existed := d.previous[id]; existed {
			continue
		}
		if mintedID != "" {
			return "", ErrNFTokenIDNotFound
		}
		mintedID = id
	}
	if mintedID == "" {
		return "", ErrNFTokenIDNotFound
	}
	return mintedID, nil
}

func forEachNFTokenID(raw any, visit func(string)) {
	switch items := raw.(type) {
	case []any:
		for _, item := range items {
			visitNFTokenItem(item, visit)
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

func visitNFTokenItem(item any, visit func(string)) {
	switch v := item.(type) {
	case ledger.NFToken:
		visitValidNFTokenID(string(v.NFTokenID), visit)
	case ledger.NFTokenWrapper:
		visitValidNFTokenID(string(v.NFToken.NFTokenID), visit)
	case map[string]any:
		visitNFTokenWrapper(v, visit)
	case ledger.FlatLedgerObject:
		visitNFTokenWrapper(v, visit)
	}
}

func visitNFTokenWrapper(wrapper map[string]any, visit func(string)) {
	var token map[string]any
	switch v := wrapper["NFToken"].(type) {
	case map[string]any:
		token = v
	case ledger.FlatLedgerObject:
		token = v
	default:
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
