package deletenode

import "github.com/btree/node"

// deleting the node
// it should still follow the markov chain

// root node,
// internal node
// leaf node

// markov chain is the mathematical system from move one state to another within a countable state
// the future state depends on the current state, not past state or future state=> markov property

func deleteNode(tree *node.BTree, target int) (bool, int) {
	// when deleting the node
	if tree.Root == nil || tree == nil {
		return false, 0
	}
	// will take out the int, that we have deleted;

	curr := tree.Root
	// 3 place to find the root node;
	

}
