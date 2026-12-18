package bplusnode

type BplusNode struct {
	Keys     []int
	Children []*BplusNode
	Leaf     bool
	Next     *BplusNode // this is the pointer for the leaf node
}

type BplusTree struct {
	Root *BplusNode
	M    int // this will be max child node it can have for internal node
}

func NewBPTree(m int) *BplusTree {
	if m < 3 {
		panic("order m must be >=3")
	}
	return &BplusTree{M: m}
}
