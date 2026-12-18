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
	// and it will involve 3 conditions
	// merging the node
	// borrowing the child node
	for curr != nil {
		// will keep on looping untill current is not nil
		i := 0
		if curr.Keys[i] == target {
			// check if the it has the minimum node required to delete the node
			// if len is less T, cannot be delete, have to merge the node, or borrow the node
			if len(curr.Keys) < tree.T {

			}
		}
		i++
	}

	return false, 0
}
