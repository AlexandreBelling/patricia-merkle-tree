package pmt

import (
	"github.com/ethereum/go-ethereum/crypto"
)

// nodeUpdateType is an enum indicating which is the type of update for the
// current node
type nodeUpdateType uint

const (
	nodeRead nodeUpdateType = iota
	nodeUpdated
	nodeDeleted
	nodeAdded
)

// Tree is a Patricia Merkle tree.
type Tree struct {
	// Nodes stores all the nodes of the tree under their path prefix. The root
	// is stored under "". The key string is the path in hexadecimal form where
	// each nibble forms a character.
	//
	// The root is stored at the empty string position
	Nodes map[string]PmtHashable
}

// NewTree returns a new empty Patricia Merkle tree.
func NewTree() *Tree {
	tree := &Tree{Nodes: make(map[string]PmtHashable)}
	tree.Nodes[""] = NullNode{}
	return tree
}

// GetRootHash returns the root hash of the tree.
func (t *Tree) GetRootHash() []byte {
	rootHash := t.Nodes[""].HashForPmt()
	// This rule should only apply if the tree is empty.
	if len(rootHash) < 32 {
		kecc := crypto.Keccak256Hash(rootHash)
		return kecc[:]
	}
	return rootHash
}

// DebugPrint prints the structure of the tree
func (t *Tree) DebugPrint() {
	root := t.Nodes[""]
	root.Prettify(0, "")
}

// SetLeaf adds a leaf in the tree under a key. The key is in "compressed" form.
// The newValue can be anything that implements [PmtHashable]. If a node already
// exists for the corresponding key it is overwritten. Otherwise, it is added.
// Setting a leaf to NULL is equivalent to removing it from the tree.
func (t *Tree) SetLeaf(key []byte, newValue []byte) {
	currPostfix := expandPath(key)
	currPrefix := Path{}
	t.setLeafSubTree(currPrefix, currPostfix, newValue)
}

// setLeafSubTree recursively sets a leaf in a subtree and returns whether the
// children node were added or deleted. Nodes that are deleted are not removed
// from the [t.Nodes] and are instead replaced by NullNodes.
func (t *Tree) setLeafSubTree(currPrefix, currPostfix Path, newValue []byte) (nodeUpdateType nodeUpdateType, newLeaf PmtHashable) {

	currNode := t.Nodes[currPrefix.String()]

	switch currNode := currNode.(type) {

	case NullNode:
		// Either an insertion (or a no-op if the newValue is null)
		return updateNullNode(t, currPrefix, currPostfix, newValue)

	case *LeafNode:
		// If the path of the current node is equal to the new node's postfix
		// then the operation consists in updating the current node's value
		// with the provided new value.
		if currNode.Path.Equal(currPostfix) {
			return updateLeafValue(t, currPrefix, currPostfix, currNode, newValue)
		}
		// Otherwise, the task affects a non-existing leaf.
		return updateBesideLeafPath(t, currPrefix, currPostfix, currNode, newValue)

	case *ExtensionNode:
		// The leaf to set is under the current extension node, so we may simply
		// propagate the call.
		if currPostfix.HasPrefix(currNode.Path) {
			return updateChildOfExtensionNode(t, currPrefix, currPostfix, currNode, newValue)
		}
		// Otherwise, the task may change the topology of the subtree.
		return updateBesideExtensionPath(t, currPrefix, currPostfix, currNode, newValue)

	case *BranchNode:
		// This may potentially result in a simplification of the current node
		// not of a deletion of it.
		return updateBranchNode(t, currPrefix, currPostfix, currNode, newValue)

	default:
		panic("unexpected node type")
	}
}

// updateNullNode performs a PMT update on a null-node
func updateNullNode(t *Tree, currPrefix, currPostfix Path, newValue []byte) (nodeUpdateType nodeUpdateType, newLeaf PmtHashable) {
	// If the node to add is also null, then the operation is a no-op
	// because we are asking to delete something that did not exist in
	// the first place.
	if len(newValue) == 0 {
		return nodeRead, NullNode{}
	}

	// Otherwise, we add a new leaf in place of the current null node which
	// amounts to an insertion.
	newLeaf = NewLeafNode(currPostfix, newValue)
	t.Nodes[currPrefix.String()] = newLeaf
	return nodeAdded, newLeaf
}

// updateLeafValue performs a PMT update for changing the value of a leaf node.
// This may either,
//   - not perform any change (if the newValue is equal to the current one)
//   - delete the current leaf (if len(newValue) = 0, but len(currValue) > 0)
//   - update the leaf value
//
// By construction, the current leaf node may not store an empty value and the
// function asserts this.
func updateLeafValue(t *Tree, currPrefix, currPostfix Path, currNode *LeafNode, newValue []byte) (status nodeUpdateType, newLeaf PmtHashable) {

	if len(currNode.Value) == 0 {
		panic("leaf node with an empty value; it should have been deleted")
	}

	// If the newNode is null, then the task is to delete the current
	// leaf node.
	if len(newValue) == 0 {
		t.Nodes[currPrefix.String()] = NullNode{}
		return nodeDeleted, NullNode{}
	}

	// If the newNode and the current node have the same hash, then the
	// operation is a no-op.
	if areSameBytes(currNode.Value, newValue) {
		return nodeRead, currNode
	}

	// Otherwise, it is an update of the currents node value.
	newLeaf = NewLeafNode(currPostfix, newValue)
	t.Nodes[currPrefix.String()] = newLeaf
	return nodeUpdated, newLeaf
}

// updateBesideLeafPath adds a new leaf in the subtree located under the prefix
// of the current leaf node. This functionw adjusts the topology of the
// subtree by adding a new branch node and possibly an extension node if needed.
// The topology change can be either:
//   - If the new node is NULL, then the operation is a no-op.
//   - If the new node and the current node share no common prefix, then
//     the current node is replaced by a branch node containing the
//     current leaf and the new leaf.
//   - If the new node and the current node share a common prefix, then
//     the current node is replaced by an extension node containing a
//     branch node containing the current leaf and the new leaf.
func updateBesideLeafPath(t *Tree, currPrefix, currPostfix Path, currNode *LeafNode, newValue []byte) (status nodeUpdateType, newNode PmtHashable) {

	if len(newValue) == 0 {
		return nodeRead, currNode
	}

	commonPrefix := getCommonPathPrefix(currNode.Path, currPostfix)

	// Regardless of whether there is a common prefix or not, we need to
	// create new branch node to join the two leaves. This code is expected
	// to work for both cases.
	//
	// Creation of an extension node and a branch node
	truncatedCurrLeaf := NewLeafNode(currNode.Path[1+len(commonPrefix):], currNode.Value)
	truncatedCurrLeafPrefix := currPrefix.AppendPath(currNode.Path[:1+len(commonPrefix)])
	t.Nodes[truncatedCurrLeafPrefix.String()] = truncatedCurrLeaf
	//
	// Inserting the new leaf
	newLeaf := NewLeafNode(currPostfix[1+len(commonPrefix):], newValue)
	if len(currPostfix) <= 1+len(commonPrefix) {
		panic("leaf with a terminated path on a branch; it never happens on Ethereum")
	}
	//
	// Inserting the branch node
	newBranch := NewBranchNode()
	newBranch.Children[currNode.Path[len(commonPrefix)]] = truncatedCurrLeaf
	newBranch.Children[currPostfix[len(commonPrefix)]] = newLeaf
	t.Nodes[currPrefix.AppendPath(commonPrefix).String()] = newBranch

	// If there is no common prefix, we can return the new branch node
	// immediately, otherwise, we have to create an intermediate extension
	// node.
	if len(commonPrefix) == 0 {
		return nodeUpdated, newBranch
	}

	newExtensionNode := NewExtensionNode(commonPrefix, newBranch)
	t.Nodes[currPrefix.String()] = newExtensionNode
	return nodeUpdated, newExtensionNode
}

// updateChildOfExtensionNode performs a PMT update happening on the children
// of the extension node. The function first propagate the update to its child
// and then may potentially update its topology depending on the outcome of the
// call.
//
// If the child is updated and becomes either an extension node or a leaf node
//
//	the function will follow the spec and simplify the current extension node
//	by merging it with its child.
//
// If the child is deleted, then the function will propagate the deletion to
// the current extension node.
func updateChildOfExtensionNode(t *Tree, currPrefix, currPostfix Path, currNode *ExtensionNode, newValue []byte) (status nodeUpdateType, newNode PmtHashable) {

	status, nNew := t.setLeafSubTree(
		currPrefix.AppendPath(currNode.Path),
		currPostfix[len(currNode.Path):],
		newValue,
	)

	if status == nodeDeleted {
		// The child has been deleted, so we need to delete the current
		// extension node as well. Since, we are updating the tree one leaf
		// after the other, this portion of the code should not be reacheable.
		t.Nodes[currPrefix.String()] = NullNode{}
		return nodeDeleted, NullNode{}
	}

	if status == nodeUpdated && isLeafNode(nNew) {

		redundantLeaf := nNew.(*LeafNode)

		// The child has been updated to become a leaf and we need to
		// merge it with the current extension node into a larger leaf
		// node. We also remove the newly formed leaf node from the
		// tree.
		newLeaf := NewLeafNode(currNode.Path.AppendPath(redundantLeaf.Path), redundantLeaf.Value)
		t.Nodes[currPrefix.String()] = newLeaf
		t.Nodes[currPrefix.AppendPath(currNode.Path).String()] = NullNode{}
		return nodeUpdated, newLeaf
	}

	if status == nodeUpdated && isExtensionNode(nNew) {

		redundantExtension := nNew.(*ExtensionNode)

		// The child has been updated to become an extension node and we
		// need to merge it with the current extension node into a
		// larger extension node. We also remove the newly formed one
		// from the tree.
		newExtension := NewExtensionNode(currNode.Path, redundantExtension.Child)
		t.Nodes[currPrefix.String()] = newExtension
		t.Nodes[currPrefix.AppendPath(currNode.Path).String()] = NullNode{}
		return nodeUpdated, newExtension
	}

	// Otherwise, we can simply update the current extension node
	// accordingly.
	currNode.Child = nNew
	currNode.invCache()
	t.Nodes[currPrefix.String()] = currNode
	return nodeUpdated, currNode
}

// updateBesideExtensionPath performs an update in the subtree under the current
// extension node and not in the subtree of it children. The function may
// perform a topology update of the subtree by inserting a new branch. It does
// as follows:
//
//   - If the new node is the NULL, value then the overall task is a no-op
//     and we can early return.
//   - If the new node and the current node share a common prefix, then
//     the current node is replaced by an extension node for the
//     common prefix and we place a branch node to fork the current
//     extension node's path and the new leaf's path. Or they don't
//     share any common prefix and we simply fork at the current prefix.
func updateBesideExtensionPath(t *Tree, currPrefix, currPostfix Path, currNode *ExtensionNode, newValue []byte) (status nodeUpdateType, newNode PmtHashable) {

	if len(newValue) == 0 {
		return nodeRead, currNode
	}

	commonPrefix := getCommonPathPrefix(currNode.Path, currPostfix)

	// Regardless of whether there is a common prefix or not, we need to
	// create new branch node to join the two leaves. This code is expected
	// to work for both cases.
	//
	// Creation of an extension node and a branch node
	truncatedCurrExtension := NewExtensionNode(currNode.Path[1+len(commonPrefix):], currNode.Child)
	truncatedCurrLeafPrefix := currPrefix.AppendPath(currNode.Path[:1+len(commonPrefix)])
	t.Nodes[truncatedCurrLeafPrefix.String()] = truncatedCurrExtension
	if len(currNode.Path) <= 1+len(commonPrefix) {
		panic("extension with a terminated path on a branch; it never happens on Ethereum")
	}
	//
	// Inserting the new leaf
	if len(currPostfix) <= 1+len(commonPrefix) {
		panic("leaf with a terminated path on a branch; it never happens on Ethereum")
	}
	newLeaf := NewLeafNode(currPostfix[1+len(commonPrefix):], newValue)
	newLeafPrefix := currPrefix.AppendPath(currPostfix[:1+len(commonPrefix)])
	t.Nodes[newLeafPrefix.String()] = newLeaf
	//
	// Inserting the branch node
	newBranch := NewBranchNode()
	newBranch.Children[currNode.Path[len(commonPrefix)]] = truncatedCurrExtension
	newBranch.Children[currPostfix[len(commonPrefix)]] = newLeaf
	t.Nodes[currPrefix.AppendPath(commonPrefix).String()] = newBranch

	// If there is no common prefix, we can return the new branch node
	// immediately, otherwise, we have to create an intermediate extension
	// node.
	if len(commonPrefix) == 0 {
		return nodeUpdated, newBranch
	}

	newExtensionNode := NewExtensionNode(commonPrefix, newBranch)
	t.Nodes[currPrefix.String()] = newExtensionNode
	return nodeUpdated, newExtensionNode
}

func updateBranchNode(t *Tree, currPrefix, currPostfix Path, currNode *BranchNode, newValue []byte) (status nodeUpdateType, newNode PmtHashable) {

	// If the current node is a branch node, we need to update the
	// corresponding child node.
	//
	// In case the child node is NULL, it may be missing from the [t.Nodes]
	// map. In that case, we preemptively add it to make the recursive call
	// work. The underlying task will be handled by the [NullNode] leg of
	// the switch statement of the child call.
	var (
		newPrefix  = currPrefix.AppendPath(currPostfix[:1])
		newPostfix = currPostfix[1:]
	)

	if isNullNode(currNode.Children[currPostfix[0]]) {
		t.Nodes[newPrefix.String()] = NullNode{}
	}

	status, newNode = t.setLeafSubTree(newPrefix, newPostfix, newValue)

	// This early return let us assume that everything going after entails the
	// current node being updated. Deletion of the current node is not possible
	// because we update the leaves one at a time.
	if status == nodeRead {
		return nodeRead, currNode
	}

	// If after a deletion, we have less than 2 non-null children, we must
	// convert the current node into an extension node or a leaf node. The
	// exact steps to take depend on the remaining node. That's because the
	// new extension node may be merged with the remaining node in case it
	// is a leaf node or an extension node.
	if status == nodeDeleted && countNonNullChildren(currNode) <= 2 {

		// remNode stores the remaining node after deletion. The procedure
		// to get it assumes that it is a lonely node.
		var (
			remNode PmtHashable
			remPos  Path
		)

		for i := range currNode.Children {
			if isNullNode(currNode.Children[i]) {
				continue
			}
			if byte(i) == currPostfix[0] {
				continue
			}
			remNode = currNode.Children[i]
			remPos = Path{byte(i)}
			break
		}

		switch remNode := remNode.(type) {

		case *LeafNode:
			newPrefix := currPrefix.AppendPath(remPos)
			newPostfix := remPos[:].AppendPath(remNode.Path)
			newLeaf := NewLeafNode(newPostfix, remNode.Value)
			t.Nodes[newPrefix.String()] = NullNode{}
			t.Nodes[currPrefix.String()] = newLeaf
			return nodeUpdated, newLeaf

		case *ExtensionNode:
			newPrefix := currPrefix.AppendPath(remPos)
			newPostfix := remPos[:].AppendPath(remNode.Path)
			newExtension := NewExtensionNode(newPostfix, remNode.Child)
			t.Nodes[newPrefix.String()] = NullNode{}
			t.Nodes[currPrefix.String()] = newExtension
			return nodeUpdated, newExtension

		case *BranchNode:
			newExtension := NewExtensionNode(remPos, remNode)
			t.Nodes[currPrefix.String()] = newExtension
			return nodeUpdated, newExtension

		default:
			panic("unexpected node type")
		}
	}

	// Otherwise, we can simply update the current node.
	currNode.Children[currPostfix[0]] = newNode
	t.Nodes[currPrefix.String()] = currNode
	currNode.invCache()
	return nodeUpdated, currNode
}
