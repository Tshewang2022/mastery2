package insertnode

import "github.com/btree/node"

func newNode(leaf bool, t int) *node.BTNode {
	return &node.BTNode{
		Keys:     make([]int, 0, 2*t-1),
		Children: make([]*node.BTNode, 0, 2*t),
		Leaf:     leaf,
	}
}

func insertNode(tree *node.BTree, k int) {
	if tree == nil {
		return
	}

	if tree.Root == nil {
		tree.Root = newNode(true, tree.T)
		tree.Root.Keys = append(tree.Root.Keys, k)
		return
	}

	// root is full: create a new root and split the old one under it
	if len(tree.Root.Keys) == 2*tree.T-1 {
		s := newNode(false, tree.T)
		s.Children = append(s.Children, tree.Root)
		splitChild(s, 0, tree.T)
		tree.Root = s
	}

	// root is now guaranteed non-full
	insertNotFull(tree.Root, k, tree.T)
}

// splitChild splits the full node parent.Children[i] and moves its
// median key up into parent.
func splitChild(parent *node.BTNode, i int, t int) {
	y := parent.Children[i] // full child
	z := newNode(y.Leaf, t) // new right sibling

	median := y.Keys[t-1]
	z.Keys = append(z.Keys, y.Keys[t:]...)

	if !y.Leaf {
		z.Children = append(z.Children, y.Children[t:]...)
		for j := t; j < len(y.Children); j++ {
			y.Children[j] = nil
		}
		y.Children = y.Children[:t]
	}
	y.Keys = y.Keys[:t-1]

	// link z as child i+1 of parent
	parent.Children = append(parent.Children, nil)
	copy(parent.Children[i+2:], parent.Children[i+1:])
	parent.Children[i+1] = z

	// move median up as key i of parent
	parent.Keys = append(parent.Keys, 0)
	copy(parent.Keys[i+1:], parent.Keys[i:])
	parent.Keys[i] = median
}

// insertNotFull inserts k into the subtree rooted at x (x is not full).
func insertNotFull(x *node.BTNode, k int, t int) {
	i := len(x.Keys) - 1

	if x.Leaf {
		x.Keys = append(x.Keys, 0)
		for i >= 0 && x.Keys[i] > k {
			x.Keys[i+1] = x.Keys[i]
			i--
		}
		x.Keys[i+1] = k
		return
	}

	for i >= 0 && x.Keys[i] > k {
		i--
	}
	i++

	if len(x.Children[i].Keys) == 2*t-1 {
		splitChild(x, i, t)
		if x.Keys[i] < k {
			i++
		}
	}
	insertNotFull(x.Children[i], k, t)
}
