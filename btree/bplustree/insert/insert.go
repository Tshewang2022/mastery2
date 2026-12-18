package insert

import "github.com/btree/bplustree/bplusnode" // this how the import has been done
// given in the 100 go mistakes and effective go documentations

func newNodeBPtree(leaf bool, m int) *bplusnode.BplusNode {
	return &bplusnode.BplusNode{
		Keys:     make([]int, 0, m-1),
		Children: make([]*bplusnode.BplusNode, 0, m),
		Leaf:     leaf,
	}

} // this is the helper function that we can have to create node

// here have to take care of tree state of the application
// child pointers, keys, and next pointer for the leaf node (state of the application)
func insertBPtree(parent *bplusnode.BplusTree, k int) *bplusnode.BplusNode {
	// insert at 3 conditions
	// 1. when the root is emtpy, means keys== empty
	// 2. when the keys is full
	// 3. when the keys are not full
	if parent.Root == nil {
		// requires intution thinking and more focused thinking to solve the problems
		parent.Root = newNodeBPtree(true, parent.M)
		// is this is a leaf node, there should be *next to next leaf
		parent.Root.Keys = append(parent.Root.Keys, k)
		return parent.Root
	}

	// that means the the key is being already full
	if len(parent.Root.Keys) == parent.M-1 {
		// if the tree is full, do the split
		// now its time to have full focus on what you are doing
		// if not you are wasting your life on something trivial
		newNode := newNodeBPtree(false, parent.M) // creating a new node, with keys=0, ptrs = nil
		newNode.Children = append(newNode.Children, parent.Root)

		splitChildBpNode(newNode, 0, parent.M)
		parent.Root = newNode
	}

	insertNotFullTree(parent.Root, k, parent.M)
}

func splitChildBpNode(y *bplusnode.BplusNode, i int, t int) {
	// how can we split the node
	m := len(y.Keys) / 2 // how can we find the median of this one;
	median := y.Keys[m]  // this will be the median

}

func insertNotFullTree() {

}
