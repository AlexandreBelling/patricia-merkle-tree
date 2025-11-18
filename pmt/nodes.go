package pmt

import (
	"bytes"
	"fmt"
	"strings"

	"golang.org/x/crypto/sha3"

	"github.com/ethereum/go-ethereum/rlp"
)

type (

	// Path encodes a string of hexadecimal nibbles, each in a single byte.
	Path []byte

	// CompletePath represents the full path of a

	// PmtHashable is the interface implemented by all nodes and leaves value
	// that may take part in the Ethereum Patricia Merkle tree. So the interface
	// also covers the transactions, storage values, receipts and accounts.
	PmtHashable interface {
		HashForPmt() []byte
		Prettify(nIndent int, prefix string)
	}

	// BranchNode is a full node of the Patricia Merkle tree.
	BranchNode struct {
		// Children is the list of child nodes. The last item is the nodes
		// terminator value.
		Children [17]PmtHashable
		// cachedHash is the cached value of the hash of the node.
		cachedHash []byte
	}

	// ExtensionNode is an extension node of the Patricia Merkle tree.
	ExtensionNode struct {
		// Path is the truncated path of the node. The full path of the node is
		// obtained as <Parent full path> || <Path>.
		Path Path
		// Child is the child node. For an extension node the child may only be
		// a [BranchNode].
		Child PmtHashable
		// cachedHash is the cached value of the hash of the node.
		cachedHash []byte
	}

	// LeafNode is a leaf node of the Patricia Merkle tree.
	LeafNode struct {
		// Path is the truncated path of the node. The full path of the node is
		// obtained as <Parent full path> || <Path>.
		Path Path
		// Value is the value of the leaf node.
		Value []byte
		// cachedHash is the cached value of the hash of the node.
		cachedHash []byte
	}

	// NullNode is a null node of the Patricia Merkle tree.
	NullNode struct{}
)

// NewBranchNode returns an empty branch node. Where all the nodes are Null.
func NewBranchNode() *BranchNode {
	new := &BranchNode{}
	for i := range new.Children {
		new.Children[i] = NullNode{}
	}
	return new
}

// NewExtensionNode creates a new extension node and validates that its path
// is non-empty.
func NewExtensionNode(path Path, child PmtHashable) *ExtensionNode {

	if len(path) == 0 {
		panic("extension with an empty path")
	}

	return &ExtensionNode{
		Path:  path,
		Child: child,
	}
}

// NewLeafNode creates a new leaf node and validates that its path has length
// at least 1 and is terminated by an 0x10 byte.
func NewLeafNode(path Path, value []byte) *LeafNode {

	if len(path) == 0 {
		panic("leaf with an empty path")
	}

	if path[len(path)-1] != 0x10 {
		panic("leaf with a non-terminated path")
	}

	return &LeafNode{
		Path:  path,
		Value: value,
	}
}

// HashForPmt implements PmtHashable. For the null node, the "hash" is just the
// encoding of an empty list in RLP. So the hash is 0x80.
func (n NullNode) HashForPmt() []byte {
	return mustRlpEncodeToBytes([]byte{})
}

func (n NullNode) Prettify(nIndent int, prefix string) {
	fmt.Print(strings.Repeat("\t", nIndent) + prefix + " -> NULL\n")
}

// HashForPmt implements PmtHashable.
func (n *LeafNode) HashForPmt() []byte {

	if n.cachedHash != nil {
		return n.cachedHash
	}

	compactKey := compactPath(n.Path)
	childrenHash := n.Value

	// The RLP encoding phase
	buf := rlp.NewEncoderBuffer(nil)
	index := buf.List()
	buf.WriteBytes(compactKey)
	buf.WriteBytes(childrenHash)
	buf.ListEnd(index)
	rlpEncodedLeaf := buf.ToBytes()
	buf.Flush()

	fmt.Printf("[local] rlp encoding leaf: %x\n", rlpEncodedLeaf)

	res := getChildRlpHash(rlpEncodedLeaf)

	n.cachedHash = res
	return res
}

func (n *LeafNode) Prettify(nIndent int, prefix string) {
	line := strings.Repeat("\t", nIndent) +
		prefix +
		fmt.Sprintf(" -> LEAF[%v] : %x\n", n.Path.String(), n.Value)

	fmt.Print(line)
}

// HashForPmt implements PmtHashable.
func (n *ExtensionNode) HashForPmt() []byte {

	if n.cachedHash != nil {
		return n.cachedHash
	}

	compactKey := compactPath(n.Path)
	childrenHash := n.Child.HashForPmt()

	// The RLP encoding phase
	buf := rlp.NewEncoderBuffer(nil)
	index := buf.List()
	buf.WriteBytes(compactKey)
	writeChildRlp(&buf, childrenHash)
	buf.ListEnd(index)
	rlpEncodedLeaf := buf.ToBytes()
	buf.Flush()

	res := getChildRlpHash(rlpEncodedLeaf)

	n.cachedHash = res
	return res
}

func (n *ExtensionNode) Prettify(nIndent int, prefix string) {
	line := strings.Repeat("\t", nIndent) +
		prefix +
		fmt.Sprintf(" -> EXTENSION[%v]\n", n.Path.String())

	fmt.Print(line)
	n.Child.Prettify(nIndent+1, "")
}

// HashForPmt implements PmtHashable.
func (n *BranchNode) HashForPmt() []byte {

	if n.cachedHash != nil {
		return n.cachedHash
	}

	buf := rlp.NewEncoderBuffer(nil)
	index := buf.List()

	for _, child := range n.Children {
		encodedChild := child.HashForPmt()
		writeChildRlp(&buf, encodedChild)
	}

	buf.ListEnd(index)
	rlpEncodedLeaf := buf.ToBytes()
	buf.Flush()

	res := getChildRlpHash(rlpEncodedLeaf)
	n.cachedHash = res
	return res
}

func (n *BranchNode) Prettify(nIndent int, prefix string) {

	line := strings.Repeat("\t", nIndent) +
		prefix + " -> BRANCH\n"

	fmt.Print(line)

	for i, child := range n.Children {
		if isNullNode(child) {
			continue
		}
		child.Prettify(nIndent+1, fmt.Sprintf("%x", i))
	}
}

// compactPath returns the compact form of a path for "forNode". The function
// derives the proper prefix from the type of "forNode" (either a *[LeafNode] or
// an *[ExtensionNode]).
func compactPath(path Path) []byte {

	var (
		isLeaf = path[len(path)-1] == 0x10
		prefix byte
	)

	if isLeaf {
		path = path[:len(path)-1]
		prefix |= 0x20
	}

	if len(path)%2 == 1 {
		prefix |= 0x10
		prefix |= path[0]
		path = path[1:]
	}

	res := make([]byte, 1+len(path)/2)
	res[0] = prefix

	for i := 0; i < len(path); i += 2 {
		res[1+i/2] = (path[i] << 4) | path[i+1]
	}

	return res
}

// getShortPathEncodingPrefix derives the encoding prefix for the short path
// encoding of a node.
func getShortPathEncodingPrefix(path Path) byte {

	prefix := byte(0)
	isLeaf := path[len(path)] == 16

	if isLeaf {
		path = path[:len(path)-1]
		prefix |= 0b10
	}

	if len(path)%2 == 1 {
		prefix |= 0b01
	}

	return prefix
}

// mustRlpEncodeToBytes wraps [rlp.EncodeToBytes] and panics on errors
func mustRlpEncodeToBytes(v interface{}) []byte {
	res, err := rlp.EncodeToBytes(v)
	if err != nil {
		panic(err)
	}
	return res
}

// getChildRlpHash hashes the input if it is larger than 32 bytes or returns
// the input directly. The child must be passed in RLP form.
func getChildRlpHash(v []byte) []byte {
	if len(v) >= 32 {
		hasher := sha3.NewLegacyKeccak256()
		hasher.Write(v)
		return hasher.Sum(nil)
	}
	return v
}

// writeChildRlp writes the bytes of the child if smaller than 32 bytes (because
// the child is expectedly already in RLP form) or writes the child as a byte
// string.
func writeChildRlp(buf *rlp.EncoderBuffer, v []byte) {
	if len(v) < 32 {
		buf.Write(v)
	} else {
		buf.WriteBytes(v)
	}
}

// isNullNode returns true if the node is a NullNode.
func isNullNode(node PmtHashable) bool {
	_, ok := node.(NullNode)
	return ok
}

// isExtensionNode returns true if the node is an ExtensionNode.
func isExtensionNode(node PmtHashable) bool {
	_, ok := node.(*ExtensionNode)
	return ok
}

// isLeafNode returns true if the node is a LeafNode.
func isLeafNode(node PmtHashable) bool {
	_, ok := node.(*LeafNode)
	return ok
}

// areSameBytes compares two byte strings.
func areSameBytes(b1, b2 []byte) bool {
	return bytes.Equal(b1, b2)
}

// countNonNullChildren returns the number of children that are not NullNodes.
func countNonNullChildren(n *BranchNode) int {
	var count int
	for _, child := range n.Children {
		if !isNullNode(child) {
			count++
		}
	}
	return count
}

// invCache invalidates the cache of the node.
func (n *BranchNode) invCache() {
	n.cachedHash = nil
}

// invCache invalidates the cache of the node.
func (n *ExtensionNode) invCache() {
	n.cachedHash = nil
}

// invCache invalidates the cache of the node.
func (n *LeafNode) invCache() {
	n.cachedHash = nil
}
