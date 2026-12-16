package node

type BTNode struct {
	Keys     []int
	Children []*BTNode
	Leaf     bool
}

type BTree struct {
	Root *BTNode
	T    int
}

func NewBTree(t int) *BTree {
	if t < 2 {
		panic("minimum degree t must be >=2")
	}

	return &BTree{T: t}
}
