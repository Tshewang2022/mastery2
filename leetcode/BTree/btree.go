package main

type BTreeNode2 struct {
	keys     []int
	children []*BTreeNode2
	leaf     bool
	t        int
}

type BTree2 struct {
	root *BTreeNode2
	t    int // min degree or node
}

// max children will be t2
// max key = 2*t-1
// min children= t
// min key =t-1

func (tree *BTree2) insert(val int) {
	// prepare the newNode
	newNode := &BTreeNode2{
		keys:     make([]int, 2*tree.t-1),
		children: make([]*BTreeNode2, 2*tree.t),
		leaf:     true,
	}

	if tree.root == nil {
		newNode.keys = append(newNode.keys, val)
		tree.root = newNode
	}

	// if the child node if full
	if len(tree.root.keys) == 2*tree.t-1 {
		// then do the split
		newNode.leaf = false
		newNode.children = append(newNode.children, tree.root)
		newNode.splitChildNode(0, tree.root, tree.t)

		// now check the value 
		if 
	}

	// if not full

}

func (tree *BTreeNode2) splitChildNode(i int, y *BTreeNode2, t int) {
	// first need to split it up

	// then move the branch, that is whats its doing
}
