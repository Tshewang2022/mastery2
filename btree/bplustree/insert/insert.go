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

func insertBPtree(val int) *bplusnode.BplusNode {
	// insert at 3 conditions
	// 1. when the root is emtpy, means keys== empty
	// 2. when the keys is full
	// 3. when the keys are not full

}
