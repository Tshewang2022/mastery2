package updatenode

import "github.com/btree/node"

// the function type should be tree *node.BTNode
func updateNode(tree *node.BTree, target int, k int) bool {
	if tree.Root == nil || tree == nil {
		return false // that means the tree is empty
	}

	// if the tree is not empty
	curr := tree.Root

	for curr != nil {
		i := 0
		for i < len(tree.Root.Keys) && target > tree.Root.Keys[i] {
			i++
		}

		if i < len(curr.Keys) && target == curr.Keys[i] {
			tree.Root.Keys[i] = k
			return true
		}

		if curr.Leaf {
			return false // this is the end of the loop
		}

	}
	return false
}
