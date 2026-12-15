package insertnode

import "github.com/btree/node"

func newNode(leaf bool, t int) *node.BTNode {
	return &node.BTNode{
		Keys:     make([]int, 0, 2*t-1),        // max len keys it can have
		Children: make([]*node.BTNode, 0, 2*t), // max child it can have
		Leaf:     leaf,
	}
}
func insertNode(tree *node.BTree, k int) {
	// so i am going to insert inside this node
	if tree == nil {
		return
	}

	if tree.Root == nil {
		tree.Root = newNode(true, tree.T)
		tree.Root.Keys = append(tree.Root.Keys, k)
		return
	}

	// if the tree is full
	if len(tree.Root.Keys) == 2*tree.T-1 {
		Node := newNode(false, tree.T)
		Node.Children = append(Node.Children, tree.Root)
		splitChild(0, tree.Root, tree.T)

		i := 0
		if Node.Keys[0] < k {
			i++
		}
		Node.Children[i].insertNotFull(k, tree.T)
		tree.Root = Node
		return
	}

	// if the tree is not full

}
func splitChild(i int, tree *node.BTNode, t int) {
	Node := newNode(tree.Leaf, t) // leaf, t

	//[1,2,3,4,5] ;
	// (0, 4,5)
	Node.Keys = append(Node.Keys, tree.Keys[t:]...)
	// median
	median := tree.Keys[t-1] // this is the median of the tree, need to pluck this out

	// if this internal node;
	if !tree.Leaf {
		Node.Children = append(Node.Children, tree.Children[t:]...)
		for j := t; i < len(tree.Children); j++ {
			tree.Children[j] = nil
		}
		tree.Children = tree.Children[:t]
	}
	tree.Keys = tree.Keys[:t-1]

	//
	tree.Children = append(tree.Children, nil) // child
	copy(tree.Children[i+2:], tree.Children[i+1:])
	tree.Children[i+1] = Node

	tree.Keys = append(tree.Keys, 0) // keys
	copy(tree.Keys[i+1:], tree.Keys[i:])
	tree.Keys[i] = median
}

func insertNotFull() {

}
