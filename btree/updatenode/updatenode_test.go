package updatenode

import (
	"testing"

	"github.com/btree/node"
)

// buildTree returns a fresh tree with t=2:
//
//	      [10, 20]
//	     /    |    \
//	[1,5]  [12,15]  [25,30]
func buildTree() *node.BTree {
	return &node.BTree{
		T: 2,
		Root: &node.BTNode{
			Keys: []int{10, 20},
			Leaf: false,
			Children: []*node.BTNode{
				{Keys: []int{1, 5}, Leaf: true},
				{Keys: []int{12, 15}, Leaf: true},
				{Keys: []int{25, 30}, Leaf: true},
			},
		},
	}
}

// inOrder returns all keys in sorted traversal order.
func inOrder(n *node.BTNode) []int {
	if n == nil {
		return nil
	}
	var out []int
	for i, key := range n.Keys {
		if !n.Leaf {
			out = append(out, inOrder(n.Children[i])...)
		}
		out = append(out, key)
	}
	if !n.Leaf {
		out = append(out, inOrder(n.Children[len(n.Keys)])...)
	}
	return out
}

func contains(keys []int, v int) bool {
	for _, x := range keys {
		if x == v {
			return true
		}
	}
	return false
}

func TestUpdateNode(t *testing.T) {
	tests := []struct {
		name   string
		target int
		newKey int
		want   bool
	}{
		{"key in root", 20, 18, true},
		{"key in left leaf", 5, 6, true},
		{"key in middle leaf", 15, 14, true},
		{"key in right leaf", 30, 31, true},
		{"key not found", 99, 100, false},
		{"missing key between values", 11, 13, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree := buildTree()

			got := updateNode(tree, tc.target, tc.newKey)
			if got != tc.want {
				t.Fatalf("updateNode(%d, %d) = %v, want %v", tc.target, tc.newKey, got, tc.want)
			}

			keys := inOrder(tree.Root)

			if tc.want {
				if contains(keys, tc.target) {
					t.Errorf("old key %d still present: %v", tc.target, keys)
				}
				if !contains(keys, tc.newKey) {
					t.Errorf("new key %d missing: %v", tc.newKey, keys)
				}
				// tree should still be sorted
				for i := 1; i < len(keys); i++ {
					if keys[i-1] > keys[i] {
						t.Errorf("tree no longer sorted: %v", keys)
					}
				}
			} else if len(keys) != 8 {
				t.Errorf("tree changed on failed update: %v", keys)
			}
		})
	}
}

func TestUpdateNodeEmpty(t *testing.T) {
	if updateNode(nil, 1, 2) {
		t.Error("nil tree should return false")
	}
	if updateNode(&node.BTree{T: 2}, 1, 2) {
		t.Error("empty tree should return false")
	}
}
