package node

type BTNode struct {
	keys     []int
	children *BTNode
	leaf     bool
}

type Btree struct {
	root *BTNode
	t    int
}
