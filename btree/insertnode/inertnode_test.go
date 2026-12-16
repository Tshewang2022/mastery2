package insertnode

import (
	"testing"

	"github.com/btree/node"
)

func TestInsert(t *testing.T) {
	tree := node.NewBTree(2)
	for _, k := range []int{10, 20, 5, 6, 12, 30, 7, 17, 3, 1, 25, 40} {
		insertNode(tree, k)
	}

	var keys []int
	var walk func(n *node.BTNode, depth int, leafDepth *int)
	walk = func(n *node.BTNode, depth int, leafDepth *int) {
		if n.Leaf {
			if *leafDepth == -1 {
				*leafDepth = depth
			} else if *leafDepth != depth {
				t.Fatalf("leaves at different depths")
			}
			keys = append(keys, n.Keys...)
			return
		}
		if len(n.Children) != len(n.Keys)+1 {
			t.Fatalf("children/keys mismatch: %d vs %d", len(n.Children), len(n.Keys))
		}
		for i, c := range n.Children {
			walk(c, depth+1, leafDepth)
			if i < len(n.Keys) {
				keys = append(keys, n.Keys[i])
			}
		}
	}
	ld := -1
	walk(tree.Root, 0, &ld)

	for i := 1; i < len(keys); i++ {
		if keys[i-1] > keys[i] {
			t.Fatalf("not sorted: %v", keys)
		}
	}
	if len(keys) != 12 {
		t.Fatalf("expected 12 keys, got %d", len(keys))
	}
}
