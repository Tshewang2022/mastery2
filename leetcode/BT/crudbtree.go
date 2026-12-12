package main

// will be peforming the crud operation on the b tree
// what are the properties of b tree
// lets start from there

// knowlegde from the book combine with commone sense and a logic
type BTreeNode struct {
	keys     []int
	leaf     bool
	t        int // number of nodes it can have in the single node
	childPtr []*BTreeNode
}

// this is the correct way of representing the node i guess
// will hold the pointer to the root node
type btree struct {
	root *BTreeNode
}

func newNode(t int, leaf bool) *BTreeNode {
	return &BTreeNode{
		keys:     make([]int, 0, 2*t-1),
		childPtr: make([]*BTreeNode, 0, 2*t),
		leaf:     leaf,
	}

}

// inserting the node and its edge cases, only one way, it split the child node
// then send median node to the root node
func (tree *btree) insertNodeBtree(k int) *BTreeNode {

	// insert at the root node, if len(keys)==0
	if tree.root == nil {
		tree.root = newNode(tree.root.t, true)
		tree.root.keys = append(tree.root.keys, k)
		return tree.root
	}

	// if the root is full
	if len(tree.root.keys) == 2*tree.root.t-1 {
		// need to split the child node
		s := newNode(tree.root.t, false)           // why can we do something like this, t.root.leaf, false
		s.childPtr = append(s.childPtr, tree.root) // copy this node and append new child together
		// then do the split
		s.splitChildNode(0, tree.root, tree.root.t)

	}

	// if the root is not full, but not empty
	// edges cases/conditions
	insertNotFull()
}

func (tree *BTreeNode) splitChild(i int, fullTree *BTreeNode, t int) {
	// now can we split the child node;
	x := newNode(t, fullTree.leaf)

	x.keys = append(x.keys, fullTree.keys[t:]...)
	// need to split the keys
	median := fullTree.keys[t-1]

	

}
