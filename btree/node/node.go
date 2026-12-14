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
