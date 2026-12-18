package updatenode

import "github.com/btree/node"

func updateNode(tree *node.BTree, target int, k int) bool {
	if tree == nil || tree.Root == nil {
		return false
	}

	curr := tree.Root
	for curr != nil {
		i := 0
		for i < len(curr.Keys) && target > curr.Keys[i] {
			i++
		}

		if i < len(curr.Keys) && target == curr.Keys[i] {
			curr.Keys[i] = k
			return true
		}

		if curr.Leaf {
			return false
		}
		curr = curr.Children[i]
	}
	return false
}

// build-> test-> ship (markov chain)
