package btree

import "fmt"

// this represents the single node in the tree
type BTreeNode struct {
	keys     []int        // keys stored in the node
	children []*BTreeNode // child pointer
	leaf     bool         // if or not
	t        int          // defines the number of keys it can fit inside the node
}

// BTree represents the B-Tree itself
type BTree struct {
	root *BTreeNode
	t    int // minimum degree
}

// insert node at the b tree is combined from
// splitting the node, and merging them

func (tree *BTree) Insert(k int) {

	newNode := &BTreeNode{
		keys:     make([]int, 0, 2*tree.t-1),
		children: make([]*BTreeNode, 0, 2*tree.t-1),
		leaf:     true,
	}
	if tree.root == nil {
		newNode.keys = append(newNode.keys, k)
		tree.root = newNode
	}

	if len(tree.root.keys) == 2*tree.t-1 {
		newNode.leaf = false
		newNode.children = append(newNode.children, tree.root)
		newNode.splitChild(0, tree.root, tree.t)

		i := 0

		if newNode.keys[0] < k {
			i++
		}

		newNode.children[i].insertNonFull(k, tree.t)
		tree.root = newNode
		return
	}

	// root is not full, insert directly

}

func (n *BTreeNode) insertNonFull(k int, t int) {
	i := len(n.keys) - 1

	if n.leaf {
		n.keys = append(n.keys, 0)
		for i >= 0 && n.keys[i] > k {
			n.keys[i+1] = n.keys[i]
			i--
		}
		n.keys[i+1] = k
		return
	}

	// find child to descend into
	for i >= 0 && n.keys[i] > k {
		i--
	}
	i++

	if len(n.children[i].keys) == 2*t-1 {
		n.splitChild(i, n.children[i], t)
		if n.keys[i] < k {
			i++
		}
	}
	n.children[i].insertNonFull(k, t)
}
func (n *BTreeNode) splitChild(i int, y *BTreeNode, t int) {
	z := &BTreeNode{
		keys:     make([]int, 0, 2*t-1),
		children: make([]*BTreeNode, 0, 2*t),
		leaf:     y.leaf,
	}

	z.keys = append(z.keys, y.keys[t:]...)
	median := y.keys[t-1]
	y.keys = y.keys[:t-1]

	if !y.leaf {
		z.children = append(z.children, y.children[t:]...)
		y.children = y.children[:t]
	}

	n.children = append(n.children, nil)
	copy(n.children[i+2:], n.children[i+1:])
	n.children[i+1] = z

	// move median key up into n
	n.keys = append(n.keys, 0)
	copy(n.keys[i+1:], n.keys[i:])
	n.keys[i] = median

}

func main() {
	//
	fmt.Println("working on the b-trees")
}
