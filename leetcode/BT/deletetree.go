package main

import (
	"slices"
)

type b2Node struct {
	keys     []int
	children []*b2Node
	leaf     bool
}

type B2tree struct {
	root *b2Node
	t    int // this will be min degree of the tree
}

// DELETE OPERATIONS

func (bt *B2tree) deleteNode(target int) {
	if bt.root == nil {
		return // if tree == emptys
	}

	// search + delete node
	bt.deleteFrom(bt.root, target)

	// i dont get it this concepts, leaf == false
	if len(bt.root.keys) == 0 && !bt.root.leaf {
		bt.root = bt.root.children[0]
	}
}

func (bt *B2tree) deleteFrom(n *b2Node, k int) {
	// search
	i, found := slices.BinarySearch(n.keys, k) // how can we implement this bst
	if found {
		if n.leaf {
			bt.deleteFromLeaf(n, i)
		} else {
			bt.deleteFromInternal(n, i)
		}
		return
	}

	if n.leaf {
		return // key does not exist in the node
	}

	// making sure that, t keys has been fulfilled
	if len(n.children[i].keys) < bt.t {
		// this bt.fillChild should return the value to sub into i
		// getting by small pieces
		i = bt.fillChild(n, i)
	}
	bt.deleteFrom(n.children[i], k)
}

func (tree *B2tree) deleteFromLeaf(n *b2Node, i int) {
	n.keys = slices.Delete(n.keys, i, i+1)
}

func (tree *B2tree) deleteFromInternal(n *b2Node, i int) {
	k := n.keys[i]

	left, right := n.children[i], n.children[i+1]

	// no mental model, just jumping around the code, thats every bad
	switch {
	// selecting to where it should get merged the node, if it has less then t
	case len(left.keys) >= tree.t:
		pred := maxKey(left)
		n.keys[i] = pred
		tree.deleteFrom(left, pred)
	case len(right.keys) >= tree.t:
		succ := minKey(right)
		n.keys[i] = succ
		tree.deleteFrom(right, succ)

		// if both the child node have only min t
		// then merge them both
	default:
		tree.mergeNode(n, i)
		tree.deleteFrom(n.children[i], k)
	}
}

// how can we sandbox the idea and test it out
func (tree *B2tree) fillChild(n *b2Node, i int) int {
	switch {
	case i > 0 && len(n.children[i-1].keys) >= tree.t:
		borrowFromLeft(n, i)
	case i < len(n.keys) && len(n.children[i+1].keys) >= tree.t:
		borrowFromRight(n, i)

	case i < len(n.keys):
		tree.mergeNode(n, i)
	default:
		tree.mergeNode(n, i-1)
		return i - 1
	}
	return i
}

func (tree *B2tree) mergeNode(parent *b2Node, i int) {
	// how is this child and siblings concepts
	child, sib := parent.children[i], parent.children[i+1]

	child.keys = append(child.keys, parent.keys[i])
	child.keys = append(child.keys, sib.keys...)

	// if this is not a leaf node
	if !child.leaf {
		child.children = append(child.children, sib.children...)
	}

	parent.keys = slices.Delete(parent.keys, i, i+1)
	parent.children = slices.Delete(parent.children, i+1, i+2)

}

func borrowFromLeft(n *b2Node, i int) {
	child, left := n.children[i], n.children[i-1]
	child.keys = slices.Insert(child.keys, 0, n.keys[i-1])
	n.keys[i-1] = left.keys[len(left.keys)-1]
	left.keys = left.keys[:len(left.keys)-1]

	if !child.leaf {
		last := left.children[len(left.children)-1]
		child.children = slices.Insert(child.children, 0, last)
		left.children = left.children[:len(left.children)-1]
	}
}

func borrowFromRight(n *b2Node, i int) {
	// this are being stored as the pointer inside the node
	// so it can accessed it
	child, right := n.children[i], n.children[i+1]

	child.keys = append(child.keys, n.keys[i])
	n.keys[i] = right.keys[0]
	right.keys = slices.Delete(right.keys, 0, 1)

	if !child.leaf {
		child.children = append(child.children, right.children[0])
		right.children = slices.Delete(right.children, 0, 1)
	}
}

func maxKey(n *b2Node) int {
	for !n.leaf {
		n = n.children[len(n.children)-1]
	}
	return n.keys[len(n.keys)-1]
}

func minKey(n *b2Node) int {
	for !n.leaf {
		n = n.children[0]
	}
	return n.keys[0]
}

// let that sink in //  common sense + logic + books

// update a node, it should be much more simple than this
