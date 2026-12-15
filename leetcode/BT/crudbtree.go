package main

// will be peforming the crud operation on the b tree
// what are the properties of b tree
// lets start from there

// knowlegde from the book combine with commone sense and a logic
type BTreeNode struct {
	keys     []int
	leaf     bool
	t        int // min degree of the tree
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

		i := 0
		if s.keys[0] < k {
			i++
		}
		s.childPtr[i].insertNotFull(k, tree.root.t)
		tree.root = s
	}

	// if the root is not full, but not empty
	// edges cases/conditions
	return tree.root.insertNotFull(k, tree.root.t)
}

func (tree *BTreeNode) insertNotFull(k int, t int) *BTreeNode {
	// find out the length
	i := len(tree.keys) - 1

	// if it is the leaf case
	if tree.leaf {
		tree.keys = append(tree.keys, 0) // new slice
		for i >= 0 && tree.keys[i] > k {
			tree.keys[i+1] = tree.keys[i]
			i--
		}
		tree.keys[i+1] = k

	}

	// for the non leaf case, internal nodes;
	for i >= 0 && tree.keys[i] > k {
		i++
	}
	i--

	// if the internal node is full
	if len(tree.childPtr[i].keys) == 2*t-1 {
		tree.splitChildNode(i, tree.childPtr[i], t)
		if tree.keys[i] < k {
			i++
		}
	}
	tree.childPtr[i].insertNotFull(k, t)
	return tree
}

func (tree *BTreeNode) splitChildNode(i int, fullTree *BTreeNode, t int) {
	// now can we split the child node;
	x := newNode(t, fullTree.leaf)

	x.keys = append(x.keys, fullTree.keys[t:]...)
	// need to split the keys
	median := fullTree.keys[t-1]

	// need to take into two account, child pointer, and the keys

	if !fullTree.leaf { // is not a leaf node
		x.childPtr = append(x.childPtr, fullTree.childPtr[t:]...)
		for j := t; j < len(fullTree.childPtr); j++ {
			fullTree.childPtr[j] = nil
		}
		fullTree.childPtr = fullTree.childPtr[:t]
	}

	fullTree.keys = fullTree.keys[:t-1]

	// now where to insert this x node in the tree node
	tree.childPtr = append(tree.childPtr, nil) // why is this given nil
	copy(tree.childPtr[i+2:], tree.childPtr[i+1:])
	tree.childPtr[i+1] = x

	// and where to take median, which it should pass to the parent node
	tree.keys = append(tree.keys, 0)
	copy(tree.keys[i+1:], tree.keys[i:])
	tree.keys[i] = median

}

// no double tasking
// deleting the node,
// 1. if target inside the leaft node
// 2. if the tager inside the internal node
// very interestin approach to the problems

// needed to come up with the clever idea to code, if not i am getting result i expected

func (tree *BTreeNode) deleteNode(targetKey int) {
	//	need to search from the root node;
	// if tree.root == nil {
	// 	return
	// }

	// search + delete, staring from the root
	// tree.deleteFrom(tree.root, targetKey)

	// delete from the root node; the root may have lost its last key in a merge
	// if len(tree.root.key) == 0 && !tree.root.leaf
}

func (tr *BTree) Delete(k int) {
	// if tr.root == nil {
	// 	return // no node to delete // lock in, if you want something greater in life
	// }
	// tr.delete(tr.root, k)
	// if len(tr.root.keys) == 0 && !tr.root.leaf {
	// 	tr.root = tr.root.childPtr[0]
	// }
}

// do i have the ability to focus on what most important and required;
func (bt *BTree) delete(target int) {

}

func mergeNode() {

}


