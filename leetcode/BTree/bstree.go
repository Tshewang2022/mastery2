package main

type btreeNode struct {
	keys     []int
	children []*btreeNode
	leaf     bool
	t        int // this will be minimum degree, which controls the tree
}

type btree struct {
	root *btreeNode
	t    int // min degree of the tree
}

// going to insert this value inside the b-tree
func (b *btree) insert(val int) {
	newNode := &btreeNode{
		keys:     make([]int, 0, 2*b.t-1),
		children: make([]*btreeNode, 0, 2*b.t),
		leaf:     false,
	}
	if b.root == nil {
		newNode.keys = append(newNode.keys, val)
		b.root = newNode
	}

	if len(newNode.keys) == 2*b.t-1 {
		// have to do the split

	}

	// if the key is not full
	// perform this operation

}

func (tree *btreeNode) splitChildNode() {

}

func (tree *btreeNode) notFullInsert(val, t int) {
	// have to compare is with already inserted value, if val is less keys[i]
	// then swap the place
	i := len(tree.keys) - 1
	if tree.leaf {
		tree.keys = append(tree.keys, 0) // making the room

		for i >= 0 && tree.keys[i] > val {
			tree.keys[i+1] = tree.keys[i]
			i-- // so this is doing the trick
		}
		tree.keys[i+1] = val
		return
	}

	// if the node is not a leaf node;
}
