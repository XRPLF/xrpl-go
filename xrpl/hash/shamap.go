package hash

import (
	"crypto/sha512"
	"encoding/binary"
	"fmt"

	"github.com/XRPLF/xrpl-go/pkg/hexutil"
)

const (
	shamapBranchFactor = 16
	shamapHashByteLen  = 32
	zeroHashHex        = "0000000000000000000000000000000000000000000000000000000000000000"
)

type shaMapNode interface {
	hashBytes() [shamapHashByteLen]byte
}

type shaMap struct {
	leafPrefix uint32
	root       *shaMapInnerNode
}

func newSHAMap(leafPrefix uint32) *shaMap {
	return &shaMap{
		leafPrefix: leafPrefix,
		root:       &shaMapInnerNode{depth: 0},
	}
}

func (m *shaMap) addItem(tagHex string, chunks ...[]byte) error {
	tagBytes, err := hexutil.DecodeFixedHex(tagHex, shamapHashByteLen)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSHAMapTag, err)
	}
	return m.addItemBytes([shamapHashByteLen]byte(tagBytes), chunks...)
}

func (m *shaMap) addItemBytes(tag [shamapHashByteLen]byte, chunks ...[]byte) error {
	leaf := &shaMapLeafNode{
		tag:    tag,
		digest: hashLeafChunks(m.leafPrefix, chunks, tag),
	}
	return m.root.addItem(leaf)
}

func (m *shaMap) hash() string {
	if !m.root.hasChild {
		return zeroHashHex
	}
	digest := m.root.hashBytes()
	return hexutil.EncodeToUpperHex(digest[:])
}

type shaMapInnerNode struct {
	children [shamapBranchFactor]shaMapNode
	depth    int
	hasChild bool
}

func (n *shaMapInnerNode) addItem(leaf *shaMapLeafNode) error {
	slot := nibbleAt(leaf.tag, n.depth)
	existing := n.children[slot]
	if existing == nil {
		n.children[slot] = leaf
		n.hasChild = true
		return nil
	}

	if cur, ok := existing.(*shaMapInnerNode); ok {
		return cur.addItem(leaf)
	}

	cur := existing.(*shaMapLeafNode)
	if cur.tag == leaf.tag {
		return ErrDuplicateSHAMapNode
	}

	branch := &shaMapInnerNode{depth: n.depth + 1}
	if err := branch.addItem(cur); err != nil {
		return err
	}
	if err := branch.addItem(leaf); err != nil {
		return err
	}
	n.children[slot] = branch
	n.hasChild = true
	return nil
}

func (n *shaMapInnerNode) hashBytes() [shamapHashByteLen]byte {
	var out [shamapHashByteLen]byte
	if !n.hasChild {
		return out
	}

	var buf [4 + shamapBranchFactor*shamapHashByteLen]byte
	binary.BigEndian.PutUint32(buf[:4], InnerNodePrefix)

	offset := 4
	for i := range shamapBranchFactor {
		if child := n.children[i]; child != nil {
			childHash := child.hashBytes()
			copy(buf[offset:offset+shamapHashByteLen], childHash[:])
		}
		offset += shamapHashByteLen
	}

	sum := sha512.Sum512(buf[:])
	copy(out[:], sum[:shamapHashByteLen])
	return out
}

type shaMapLeafNode struct {
	tag    [shamapHashByteLen]byte
	digest [shamapHashByteLen]byte
}

func (n *shaMapLeafNode) hashBytes() [shamapHashByteLen]byte {
	return n.digest
}

func sha512HalfPrefixed(prefix uint32, chunks ...[]byte) [shamapHashByteLen]byte {
	h := sha512.New()
	var prefixBytes [4]byte
	binary.BigEndian.PutUint32(prefixBytes[:], prefix)
	_, _ = h.Write(prefixBytes[:])
	for _, chunk := range chunks {
		_, _ = h.Write(chunk)
	}

	var full [sha512.Size]byte
	h.Sum(full[:0])
	return [shamapHashByteLen]byte(full[:shamapHashByteLen])
}

func hashLeafChunks(prefix uint32, chunks [][]byte, tag [shamapHashByteLen]byte) [shamapHashByteLen]byte {
	h := sha512.New()
	var prefixBytes [4]byte
	binary.BigEndian.PutUint32(prefixBytes[:], prefix)
	_, _ = h.Write(prefixBytes[:])
	for _, chunk := range chunks {
		_, _ = h.Write(chunk)
	}
	_, _ = h.Write(tag[:])

	var full [sha512.Size]byte
	h.Sum(full[:0])
	return [shamapHashByteLen]byte(full[:shamapHashByteLen])
}

func nibbleAt(tag [shamapHashByteLen]byte, depth int) int {
	b := tag[depth/2]
	if depth%2 == 0 {
		return int(b >> 4)
	}
	return int(b & 0x0F)
}
