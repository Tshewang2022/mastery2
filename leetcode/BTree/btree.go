package main

import (
	"fmt"
	"strings"
)

// BTreeNode is a single node in the tree.
type BTreeNode struct {
	keys     []int        // sorted keys stored in this node
	children []*BTreeNode // child pointers (len(keys)+1 for internal nodes)
	leaf     bool         // true if the node has no children
}

// BTree is the tree itself. t is the minimum degree:
// every node holds at most 2t-1 keys and every non-root node at least t-1.
type BTree struct {
	root *BTreeNode
	t    int
}

// NewBTree creates an empty tree with minimum degree t (t >= 2).
func NewBTree(t int) *BTree {
	if t < 2 {
		panic("minimum degree t must be >= 2")
	}
	return &BTree{t: t}
}

func newNode(t int, leaf bool) *BTreeNode {
	return &BTreeNode{
		keys:     make([]int, 0, 2*t-1),
		children: make([]*BTreeNode, 0, 2*t),
		leaf:     leaf,
	}
}

// Search reports whether k is in the tree.
func (tree *BTree) Search(k int) bool {
	if tree.root == nil {
		return false
	}
	return tree.root.search(k)
}

func (n *BTreeNode) search(k int) bool {
	i := 0
	for i < len(n.keys) && k > n.keys[i] {
		i++
	}
	if i < len(n.keys) && n.keys[i] == k {
		return true
	}
	if n.leaf {
		return false
	}
	return n.children[i].search(k)
}

// Insert adds k to the tree. Duplicate keys are ignored.
func (tree *BTree) Insert(k int) {
	if tree.Search(k) {
		return
	}

	// Empty tree: the new key becomes a one-key leaf root.
	if tree.root == nil {
		tree.root = newNode(tree.t, true)
		tree.root.keys = append(tree.root.keys, k)
		return
	}

	// Root is full: split it, which makes the tree one level taller.
	if len(tree.root.keys) == 2*tree.t-1 {
		s := newNode(tree.t, false)
		s.children = append(s.children, tree.root)
		s.splitChild(0, tree.root, tree.t)

		i := 0
		if s.keys[0] < k {
			i++
		}
		s.children[i].insertNonFull(k, tree.t)
		tree.root = s
		return
	}

	// Root has room: insert directly.
	tree.root.insertNonFull(k, tree.t)
}

// insertNonFull inserts k into the subtree rooted at n, which must not be full.
func (n *BTreeNode) insertNonFull(k int, t int) {
	i := len(n.keys) - 1

	// this is the leaf cases
	if n.leaf {
		n.keys = append(n.keys, 0) // make room
		for i >= 0 && n.keys[i] > k {
			n.keys[i+1] = n.keys[i]
			i--
		}
		n.keys[i+1] = k
		return
	}

	// and this is the non leaf cases
	// Find the child to descend into.
	for i >= 0 && n.keys[i] > k {
		i--
	}
	i++

	// Split the child first if it is full.
	if len(n.children[i].keys) == 2*t-1 {
		n.splitChild(i, n.children[i], t)
		if n.keys[i] < k {
			i++
		}
	}
	n.children[i].insertNonFull(k, t)
}

// splitChild splits the full child y = n.children[i] into two nodes
// and moves y's median key up into n at index i.
func (n *BTreeNode) splitChild(i int, y *BTreeNode, t int) {
	z := newNode(t, y.leaf) // 

	// z takes the upper t-1 keys of y.
	z.keys = append(z.keys, y.keys[t:]...)
	median := y.keys[t-1]

	// z takes the upper t children of y (internal nodes only).
	if !y.leaf {
		z.children = append(z.children, y.children[t:]...)
		for j := t; j < len(y.children); j++ {
			y.children[j] = nil // drop stale pointers
		}
		y.children = y.children[:t]
	}
	y.keys = y.keys[:t-1]

	// Insert z as n.children[i+1].
	n.children = append(n.children, nil)
	copy(n.children[i+2:], n.children[i+1:])
	n.children[i+1] = z

	// Insert the median into n.keys[i].
	n.keys = append(n.keys, 0)
	copy(n.keys[i+1:], n.keys[i:])
	n.keys[i] = median
}

// InOrder returns all keys in sorted order.
func (tree *BTree) InOrder() []int {
	var out []int
	if tree.root != nil {
		tree.root.inOrder(&out)
	}
	return out
}

func (n *BTreeNode) inOrder(out *[]int) {
	for i, k := range n.keys {
		if !n.leaf {
			n.children[i].inOrder(out)
		}
		*out = append(*out, k)
	}
	if !n.leaf {
		n.children[len(n.keys)].inOrder(out)
	}
}

// Print shows the tree structure, one node per line, indented by depth.
func (tree *BTree) Print() {
	if tree.root == nil {
		fmt.Println("(empty)")
		return
	}
	tree.root.print(0)
}

func (n *BTreeNode) print(depth int) {
	fmt.Printf("%s%v\n", strings.Repeat("    ", depth), n.keys)
	if !n.leaf {
		for _, c := range n.children {
			c.print(depth + 1)
		}
	}
}

func main() {
	tree := NewBTree(2)

	for _, k := range []int{10, 20, 30, 40, 50, 60, 70, 5, 15, 25} {
		tree.Insert(k)
	}

	fmt.Println("structure:")
	tree.Print()
	fmt.Println("in-order: ", tree.InOrder())
	fmt.Println("search 25:", tree.Search(25))
	fmt.Println("search 99:", tree.Search(99))
}

// needed to come up with the clever idea to code, if not i am getting result i expected
