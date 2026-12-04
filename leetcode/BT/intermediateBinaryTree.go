package main

// 95. Unique binary search trees II
type rootNode struct {
	root *TreeNode
}

func generateTrees(n int) []*TreeNode {

	if n == 0 {
		return []*TreeNode{}
	}

	return build(1, n)

}

func build(lo, hi int) []*TreeNode {

	if lo > hi {
		return []*TreeNode{nil}
	}

	var trees []*TreeNode
	for i := lo; i <= hi; i++ {
		leftTrees := build(lo, i-1)
		rightTree := build(i+1, hi)

		// i did not understand this, how it works, and the logic behind it
		for _, left := range leftTrees {
			for _, right := range rightTree {
				trees = append(trees, &TreeNode{val: i, left: left, right: right})
			}
		}
	}
	return trees

}

// classic recursion solutions with time complexity of O(n*2)
// func numTrees(n int) int {
// 	return countTrees(1, n)

// }

// func countTrees(lo, hi int) int {
// 	totalCount := 0
// 	if lo > hi {
// 		return 1
// 	}

// 	for i := lo; i <= hi; i++ {
// 		leftTreeCount := countTrees(lo, i-1)
// 		rightTreeCount := countTrees(i+1, hi)

// 		totalCount += leftTreeCount * rightTreeCount
// 	}
// 	return totalCount

// }

// now lets try with memoizations

func numTrees(n int) int {
	memo := make([]int, n+1)

	return count(n, memo)

}

func count(nodes int, memo []int) int {
	if nodes <= 1 {
		return 1
	}

	if memo[nodes] != 0 {
		return memo[nodes]
	}

	total := 0
	for root := 1; root <= nodes; root++ {
		total += count(root-1, memo) * count(nodes-root, memo)
	}

	memo[nodes] = total
	return total
}

func isValidBST(root *TreeNode) bool {
	// can be implemented both using queue and stack

	stack := []*TreeNode{}
	var prev *int
	curr := root

	for curr != nil || len(stack) > 0 {
		for curr != nil {
			stack = append(stack, curr)
			curr = curr.left
		}

		curr = stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if prev != nil && curr.val <= *prev {
			return false
		}

		prev = &curr.val
		curr = curr.right
	}

	return true

}

// how to make every minute count
// what it takes be a champion and winner
// checking what if this works out from now on
// got lost on the curosity and wasted all my thoughts on that
// now back to the work

// func recoverTree(root *TreeNode) {
// 	// general rule here is, that, left < root  < right
// 	if root == nil {
// 		return
// 	}
// 	// have to use inorder traversal for this;
// 	var stack []*TreeNode
// 	var nodes []*TreeNode
// 	curr := root

// 	// messed up logic here; cannot mess up here;
// 	// i thought i understand it, but not, i did not understand it
// 	for curr != nil || len(stack) > 0 {
// 		// needed to follow the sepecific rule here;

// 		for curr != nil {
// 			stack = append(stack, curr)
// 			curr = curr.left
// 		}
// 		curr = stack[len(stack)-1]
// 		stack = stack[:len(stack)-1]

// 		nodes = append(nodes, curr)
// 		curr = curr.right
// 	}

// 	for i := 0; i < len(nodes)-1; i++ {
// 		for j := i + 1; j < len(nodes); j++ {
// 			if stack[i].val > stack[j].val {
// 				// the swap the value
// 				nodes[i].val, nodes[j].val = nodes[j].val, nodes[i].val
// 			}
// 		}
// 	}
// } // has time o(n*2) and space of o(n)

// two leetcode every day from now on;
// so how can we optimize this solutions

// how would i approach o(n) time complexity

func recoverTree(root *TreeNode) {
	var first, second, prev *TreeNode
	var stack []*TreeNode
	curr := root

	for curr != nil || len(stack) > 0 {
		for curr != nil {
			stack = append(stack, curr)
			curr = curr.left
		}

		curr = stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if prev != nil && prev.val > curr.val {
			if first == nil {
				first = prev
			}
			second = curr
		}

		prev = curr
	}

	if first != nil && second != nil {
		first.val, second.val = second.val, first.val
	}
}

// func levelOrder(root *TreeNode) [][]int {
// 	// given the root of binary tree, return the lever order traversal of its nodes values
// 	// output: [[3], [9,20], [15,7]]
// 	if root == nil {
// 		return nil
// 	}

// 	queue := []*TreeNode{root}

// 	for len(queue) > 0 {
// 		curr := queue[0]
// 		queue = queue[1:]

// 		// how can we keep track of this level, if same level, directly put into in 2d array
// 		// this will not work,
// 		for curr != nil {
// 			// level++;  this will work
// 			// for the second level it will work, but for the deeper level, what is required
// 			// and what solution is there;
// 			if curr.left != nil {
// 				queue = append(queue, curr.left)
// 			}

// 			if curr.right != nil {
// 				queue = append(queue, curr.right)
// 			}
// 			// level++;
// 			// how can we keep track of the child node, that belong to same height,
// 		}
// 	}
// }

// very interesting solutions and seems like fun to me; just like a puzzle
func levelOrder(root *TreeNode) [][]int {
	// that is very interesting and brilliant
	if root == nil {
		return [][]int{}
	}

	var result [][]int
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		levelSize := len(queue)
		currentLevel := make([]int, 0, levelSize)

		for i := 0; i < levelSize; i++ {
			curr := queue[0]
			queue = queue[1:]

			currentLevel = append(currentLevel, curr.val)

			if curr.left != nil {
				queue = append(queue, curr.left)
			}
			if curr.right != nil {
				queue = append(queue, curr.right)
			}
		}
		result = append(result, currentLevel)
	}
	return result
}

func zigzagLevelOrder(root *TreeNode) [][]int {
	if root == nil {
		return [][]int{}
	}

	queue := []*TreeNode{root}
	var result [][]int
	leftToRight := true

	for len(queue) > 0 {
		levelSize := len(queue)
		currentLevelNode := make([]int, 0, levelSize)

		for i := 0; i < levelSize; i++ {

			curr := queue[0]
			queue = queue[1:]

			idx := 1
			if !leftToRight {
				idx = levelSize - 1 - i
			}

			currentLevelNode[idx] = curr.val

			if curr.left != nil {
				queue = append(queue, curr.left)
			}
			if curr.right != nil {
				queue = append(queue, curr.right)
			}

		}
		result = append(result, currentLevelNode)
		leftToRight = !leftToRight
	}
	return result

}

// func buildTree(preorder []int, inorder []int) *TreeNode {

// 	// so the main root of the entire come from the preorder
// 	// root-> left->right
// 	// so now find the root from inside the inorder, everything to the left
// 	// belong the left sub tree, and everything to the right belong to the right subtree

// 	root := []*TreeNode{}
// 	// now find it recursivly;
// 	if len(preorder) == 0 || len(inorder) == 0 {
// 		return nil
// 	}

// 	for i := 0; i < len(preorder)-1; i++ {
// 		root = append(root.val, preorder[i])

// 	}

// }

func buildTree(preorder []int, inorder []int) *TreeNode {
	if len(preorder) == 0 {
		return nil
	}
	root := &TreeNode{val: preorder[0]}
	stack := []*TreeNode{root}
	idx := 0

	// what am i lacking?? and on what i need to improve onnnnnnn
	// seems like i am not paying much attention to the detail
	// seems like i dont get concepts 100 percent right

	for i := 1; i < len(preorder); i++ {
		currVal := preorder[i]
		node := stack[len(stack)-1]

		if node.val != inorder[idx] {
			node.left = &TreeNode{val: currVal}
			stack = append(stack, node.left)
		} else {
			for len(stack) > 0 && stack[len(stack)-1].val == inorder[idx] {
				node = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				idx++
			}
			node.right = &TreeNode{val: currVal}
			stack = append(stack, node.right)
		}

	}
	return root

}

func levelOrderBottom(root *TreeNode) [][]int {
	if root == nil {
		return [][]int{}
	}

	// its all about managing the state of the functions using
	// queue and stack
	stack := []*TreeNode{root}
	var tree [][]int

	for len(stack) > 0 {

	}

	return tree

}
