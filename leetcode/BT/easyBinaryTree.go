package main

import (
	"fmt"
	"math"
	"strconv"
)

type TreeNode struct {
	val   int
	left  *TreeNode
	right *TreeNode
}

func isBalanced(root *TreeNode) bool {
	if root == nil {
		return true
	}

	if abs(height(root.left), height(root.right)) > 1 {
		return false
	}
	return isBalanced(root.left) && isBalanced(root.right)

}

// breaking down into small parts;
func abs(x, y int) int {
	if x >= y {
		return x - y
	}
	return y - x
}

func height(root *TreeNode) int {

	// how does this code dry run works?
	if root == nil {
		return 0
	}
	// here it computes only the height;
	left_h := height(root.left) + 1
	right_h := height(root.right) + 1

	h := max(left_h, right_h)
	return h

}

// working on the insert

func insertNode(root *TreeNode, val int) *TreeNode {

	if root == nil {
		return &TreeNode{val: val}
	}

	if val < root.val {
		root.left = insertNode(root.left, val)
	} else {
		root.right = insertNode(root.right, val)
	}
	return root

}

func inorders(n *TreeNode) {

	if n == nil {
		return
	}
	inorders(n.left)
	fmt.Print(n.val, " ")
	inorders(n.right)
}

// rotation; all this concepts of rotations are just the concepts of the swaping between
// state variables, simple as that;
func rightRotation(root *TreeNode) *TreeNode {
	current := root.left
	root.left = current.right
	current.right = root
	return root
}

func leftRotation(root *TreeNode) *TreeNode {
	current := root.right
	root.right = current.left
	current.left = root
	return root
}

// func insertBalancedTree(root *TreeNode, val int) *TreeNode {
// 	newNode := &TreeNode{val: val}

// 	if root == nil {
// 		root = newNode
// 	}
// 	if val < root.val {
// 		root.left = insertBalancedTree(root.left, val)
// 		if isBalanced(root.left) == false {
// 			// performs rotations;
// 			rotation(root.left)
// 		}

// 	} else {
// 		root.right = insertBalancedTree(root.right, val)
// 		if isBalanced(root.right) == false {
// 			// performs rotations
// 			rotation(root.right)
// 		}
// 	}
// 	return root

// }

func findTargetSum(targetSum int, root *TreeNode) bool {
	// this is going to be another base case
	if root == nil {
		return false
	}

	targetSum -= root.val

	if root.left == nil && root.right == nil {
		return targetSum == 0
	}

	leftSum := findTargetSum(targetSum, root.left)
	rightSum := findTargetSum(targetSum, root.right)

	if leftSum == false && rightSum == false {
		return false
	}

	return true
}

func invertTree(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	// just need to swap the children;
	current := root.left
	root.left = root.right
	root.right = current

	invertTree(root.left)
	invertTree(root.right)

	return root

}

func levelOrderTraversal(root *TreeNode) {
	if root == nil {
		return
	}

	// need to write the implmentation of queue
	// when the queue is not empty;
	q := &Queue[*TreeNode]{}
	q.Enqueue(root)

	for !q.IsEmpty() {
		root, _ := q.Dequeue()
		fmt.Print(root.val, " ")
		if root.left != nil {
			q.Enqueue(root.left)
		}

		if root.right != nil {
			q.Enqueue(root.right)
		}
	}

	fmt.Println()

}

func binaryTreePaths(root *TreeNode) []string {

	var result []string

	if root == nil {
		return result
	}

	if root.left == nil && root.right == nil {
		return []string{strconv.Itoa(root.val)}
	}

	for _, p := range binaryTreePaths(root.left) {
		result = append(result, strconv.Itoa(root.val)+"->"+p)
	}

	for _, p := range binaryTreePaths(root.right) {
		result = append(result, strconv.Itoa(root.val)+"->"+p)
	}

	return result

}

func returnSlice(val int) []int {
	if val != 0 {
		return []int{val}
	}
	return nil
}

func sumOfLeftLeaves(root *TreeNode) int {

	sum := 0
	if root == nil {
		return 0
	}

	if root.left != nil && root.left.left == nil && root.left.right == nil {
		sum += root.left.val
	}

	// this means it has reached leave node
	sum += sumOfLeftLeaves(root.right)
	sum += sumOfLeftLeaves(root.left)

	return sum

}

func findMode(root *TreeNode) []int {
	var mode []int
	var prev *TreeNode
	currentCount, maxCount := 0, 0

	var inorder func(node *TreeNode)

	inorder = func(node *TreeNode) {
		if node == nil {
			return
		}

		inorder(node.left)

		if prev != nil && prev.val == node.val {
			currentCount++
		} else {
			currentCount = 1
		}

		if currentCount > maxCount {
			maxCount = currentCount
			mode = []int{node.val}

		} else if currentCount == maxCount {
			mode = append(mode, node.val)
		}

		prev = node
	}
	inorder(root)

	return mode
}

func getMinimumDifference(root *TreeNode) int {
	var minDiff int
	var prev *TreeNode
	var inorder func(node *TreeNode)

	inorder = func(node *TreeNode) {
		if node == nil {
			return
		}
		inorder(node.left)

		if prev != nil {
			diff := node.val - prev.val
			if diff < minDiff {
				minDiff = diff
			}
		}

		prev = node
		inorder(node.right)
	}
	inorder(root)

	return minDiff
}

func diameterOfBinaryTree(root *TreeNode) int {
	maxDiameter := 0

	var height func(node *TreeNode) int
	height = func(node *TreeNode) int {
		if node == nil {
			return 0
		}

		left := height(root.left)
		right := height(root.right)

		// this is the main logic of the code;
		if left+right > maxDiameter {
			maxDiameter = left + right
		}

		if right > left {
			return right + 1
		}
		return left + 1
	}
	height(root)
	return maxDiameter
}

// need to find this algorithm myself

func findTilt(root *TreeNode) int {
	tiltSum := 0
	var tilt func(node *TreeNode) int
	tilt = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		leftSum := tilt(node.left)
		rightSum := tilt(node.right)
		diff := abs(leftSum, rightSum)
		tiltSum += diff
		return leftSum + rightSum + node.val

	}
	tilt(root)
	return tiltSum

}

func mergeTrees(root1 *TreeNode, root2 *TreeNode) *TreeNode {

	if root1 == nil {
		return root2
	}

	if root2 == nil {
		return root1
	}

	merged := &TreeNode{val: root1.val + root2.val}
	merged.left = mergeTrees(root1.left, root2.right)
	merged.right = mergeTrees(root1.right, root2.right)

	return merged

}

// need to solve 4 problems today;

// reflection on what to improve and how to improve
// need to get into more basic things
// how does the data structure works, and what are there drawbacks;
// need to focus on more basic things;
// i think i dont know the boundry, should be able to tell if it can work
// or if it will fail, because of the building block
// thats where the experience and ability to visualize the problem and solutions
// will come in place
// like traversal methods=> bfs, dfs, recursions;
// what goes in, and what comes out;
// i understands, how it works and but not able to combine them to solve bigger problems
// so basically lacking the fundementalss
// traversal methods => dfs
// stack, queue, linked list, maps and hash table
// after having this solid foundations, we can then say how its fits into my solutions
// will be able to code it out more effectively and efficiently
// even the solution is wrong, i will be able to express my ideas into the code
// thats why i study more in details with regards to fundamentals
// i think i work well with primitives basics
// but around the mid level i struggle, i guess

// stack and queue implementations
// stack, queue is the data structure

// ability to understand slice(arrays) will help termendously,
// because under the hood, most of the complex data structure and algo, use itsr

type stack struct {
	// so we are using the slice
	items []int
}

func (s *stack) Push(val int) {
	s.items = append(s.items, val)
}

func (s *stack) Pop() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}

	front := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return front, true
}

func (s *stack) IsEmpty() bool {
	if len(s.items) == 0 {
		return false
	}
	return true

}

// queue data types;

type queue struct {
	items []int
}

func (q *queue) enqueue(val int) {

	q.items = append(q.items, val)

}

func (q *queue) dequeue() {
	if q.IsEmpty() {
		return
	}
	q.items = q.items[1:]
}

func (q *queue) IsEmpty() bool {
	if len(q.items) == 0 {
		return true
	}
	return false
}

// for the tree, we need understanding of the recursions
// traversal methods and types;
// maybe my understanding of linked list is limited;

// stack for integers
func levelOrderTraversal2(root *TreeNode) {
	q := &Queue[*TreeNode]{}
	q.Enqueue(root)
	if !q.IsEmpty() {
		root, _ := q.Dequeue()
		if root.left != nil {
			q.Enqueue(root.left)
		}

		if root.right != nil {
			q.Enqueue(root.right)
		}

		fmt.Println()

	}

}

func averageOfLevels(root *TreeNode) []float64 {
	if root == nil {
		return []float64{}
	}

	var averages []float64
	queue := []*TreeNode{root}

	// wanted to look for this solution;
	for len(queue) > 0 {
		levelSize := len(queue)
		levelSum := 0

		for i := 0; i < levelSize; i++ {

			// so everything from here will depend on the context of the node
			node := queue[0]
			queue = queue[1:] // Dequeue front element

			levelSum += node.val

			if node.left != nil {
				queue = append(queue, node.left)
			}
			if node.left != nil {
				queue = append(queue, node.right)
			}
		}

		averages = append(averages, float64(levelSum)/float64(levelSize))
	}

	return averages

}

func findTarget(root *TreeNode, k int) bool {
	var vals []int

	var collect func(node *TreeNode)
	collect = func(node *TreeNode) {
		if node == nil {
			return
		}
		vals = append(vals, node.val)
		collect(node.left)
		collect(node.right)
	}
	collect(root)

	for i := 0; i < len(vals); i++ {
		for j := i + 1; j < len(vals); j++ {
			if vals[i]+vals[j] == k {
				return true
			}
		}
	}
	return false
}

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func searchBST(root *TreeNode, val int) *TreeNode {
	if root == nil || root.val == val {
		return root
	}

	if val < root.val {
		return searchBST(root.left, val)
	}

	return searchBST(root.right, val)
}

func checkTree(root *TreeNode) bool {
	// questions?"":"";
	// give tree has only 3 nodes, 1 root, 2 children
	// if root.Val == root.left.val + root.right.val ?"true":"false"

	if root == nil {
		return false
	}

	sum := root.left.val + root.right.val
	if sum == root.val {
		return true
	}
	return false
}

func isCousins(root *TreeNode, x int, y int) bool {

	queue := []*TreeNode{root}

	for len(queue) > 0 {
		size := len(queue)
		foundX, foundY := false, false

		for i := 0; i < size; i++ {
			node := queue[0]
			queue = queue[1:]

			// Same parent => siblings, not cousins
			if node.left != nil && node.right != nil {
				l, r := node.left.val, node.right.val
				if (l == x && r == y) || (l == y && r == x) {
					return false
				}
			}

			if node.val == x {
				foundX = true
			}
			if node.val == y {
				foundY = true
			}

			if node.left != nil {
				queue = append(queue, node.left)
			}
			if node.right != nil {
				queue = append(queue, node.right)
			}
		}

		// Both found on the same level (and not siblings)
		if foundX && foundY {
			return true
		}
		// Only one found on this level => different depths
		if foundX || foundY {
			return false
		}
	}

	return false
}

// to have more leverage, have to put more effort and think more
func isSubtree(root *TreeNode, subRoot *TreeNode) bool {
	if subRoot == nil {
		return true
	}
	if root == nil {
		return false
	}

	if isSame(root, subRoot) {
		return true
	}

	return isSubtree(root.left, subRoot) || isSubtree(root.right, subRoot)
}

func isSame(a, b *TreeNode) bool {

	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	if a.val != b.val {
		return false
	}
	return isSame(a.left, b.left) && isSame(a.right, b.right)

}

func increasingBST(root *TreeNode) *TreeNode {
	// so this should be implemented here;
	newNode := &TreeNode{}
	tail := newNode

	if root == nil {
		return nil
	}
	var inorder func(node *TreeNode)
	inorder = func(node *TreeNode) {
		if node == nil {
			return
		}

		inorder(node.left)
		// attach node to tail, and move tail forward
		tail.right = &TreeNode{val: node.val}
		tail = tail.right

		inorder(node.right)
	}
	inorder(root)
	return newNode.right
}

func inorder2(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	newTree := &TreeNode{val: root.val}
	newTree.left = inorder2(root.left)
	newTree.right = inorder2(root.right)

	return newTree

}

func rangeSumBST(root *TreeNode, low int, high int) int {

	if root == nil {
		return 0
	}

	if root.val < low {
		return rangeSumBST(root.right, low, high)
	}

	if root.val > high {
		return rangeSumBST(root.left, low, high)
	}

	return root.val + rangeSumBST(root.left, low, high) + rangeSumBST(root.right, low, high)
}

// why find out why this is wrong and wont work, and will dry this code;

// this is the first try, havent dry run this code, and obiviously
// func findSecondMinimumValue(root *TreeNode) int {
// 	if root == nil {
// 		return 0
// 	}

// 	smallest := root.val
// 	secondHighest := root.val

// 	if smallest == root.val {
// 		smallest = findSecondMinimumValue(root.left)
// 	}
// 	// so how can we find the second smallest
// 	// this should be modified;
// 	// so this condition will execute only for the first time
// 	if smallest == secondHighest && smallest < root.left.val {
// 		secondHighest = root.left.val
// 	}
// 	if smallest == secondHighest && smallest < root.right.val {
// 		secondHighest = root.right.val
// 	}

// 	if secondHighest < root.val && smallest < secondHighest {
// 		secondHighest = root.val
// 	}

// 	findSecondMinimumValue(root.left)
// 	findSecondMinimumValue(root.right)
// 	return secondHighest
// }

func findSecondMinimumValue(root *TreeNode) int {
	if root == nil && root.left == nil {
		return -1
	}

	left, right := root.left.val, root.right.val

	if left == root.val {
		left = findSecondMinimumValue(root.left)
	}

	if right == root.val {
		right = findSecondMinimumValue(root.right)
	}

	if left != -1 && right != -1 {
		return min(left, right)
	}

	if left != -1 {
		return left
	}

	return right
}

func findSecondMinimumValue2(root *TreeNode) int {

	if root == nil {
		return -1
	}

	// smallest
	min := root.val // this approach i got correct

	// second smallest

	second := -1

	// for this i got around 90 percent correct, but messed up few cases;
	var dfs func(node *TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}

		if node.val > min {
			if second == -1 || node.val < second {
				second = node.val
			}
			return
		}
		dfs(root.left)
		dfs(root.right)
	}
	dfs(root)
	return second

}

// wrong solutions;
// func leafSimilar(root1 *TreeNode, root2 *TreeNode) bool {

// 	// compare the tree leave of root1 and root2, is same, true, if not false
// 	if root1 == nil && root2 == nil {
// 		// it does not have a leave;
// 		return false
// 	}

// 	// the common concepts; compares
// 	var queue1 []int
// 	var quque2 []int

// 	// first sign required nested function
// 	if root1.left == nil {
// 		queue1 = append(queue1, root1.val)
// 	}

// 	if root1.right == nil {
// 		queue1 = append(queue1, root1.val)
// 	}

// 	if root2.left == nil {
// 		quque2 = append(quque2, root2.val)
// 	}

// 	if root2.right == nil {
// 		quque2 = append(quque2, root2.val)
// 	}

// 	left := leafSimilar(root1.left, root2.left) // what will this return
// 	right := leafSimilar(root1.right, root2.right)

// 	// second is here, cannot compare out the recursion
// 	if left == right {
// 		return true
// 	}

// 	return false

// }

func leafSimilar2(root1 *TreeNode, root2 *TreeNode) bool {
	var leaves []int

	var collect func(node *TreeNode)
	collect = func(node *TreeNode) {
		if node == nil {
			return
		}

		if node.left == nil && node.right == nil {
			leaves = append(leaves, node.val)
			return
		}
		collect(node.left)
		collect(node.right)
	}

	collect(root1) // this will be written inside the var leaves1 []int
	leaves1 := leaves

	leaves = nil
	collect(root2)

	leaves2 := leaves

	if len(leaves1) != len(leaves2) {
		return false
	}

	for i := range leaves1 {
		if leaves1[i] != leaves2[i] {
			return false
		}
	}

	return true
}

func minDiffInBST(root *TreeNode) int {
	// return only the min diff between the node
	minDiff := math.MaxInt

	var prev *TreeNode

	// this is wrong, because
	var dfs func(node *TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}
		dfs(node.left)
		if prev != nil {
			diff := node.val - prev.val
			if diff < minDiff {
				minDiff = diff
			}
		}

		dfs(node.right)
	}
	return minDiff
}

func isUnivalTree(root *TreeNode) bool {
	// if all the node.val same, return true, if not false
	if root == nil {
		return false
	}
	val := root.val
	var preorder func(node *TreeNode) bool
	preorder = func(node *TreeNode) bool {
		if node == nil {
			return true
		}
		if node.val != val {
			return false
		}
		return preorder(node.left) && preorder(node.right)
	}

	return preorder(root)
}

// when on the tree, reading is very important(in short, traversing the tree)
// be it any data, that is the most important concept, if you dont know
// what you are reading, you cannot devise the any alogrithm and concepts
// you have in the head;

// how to read the tree

type newTree struct {
	Val         int
	LeftBranch  *newTree
	RightBranch *newTree
}

// so how can we travers this tree;
// how can we connect another tree t this
// how can we update this tree
// how can we delete this tree
// this are the very basic questions, that we need to ask to build the foundations

// operations that we can do on this tree
// create

// there is gap in understanding this concepts;
// its a double linked list
func (t *newTree) doubleLinkedList(val int) *newTree {
	// create a new tree
	tree := &newTree{Val: val}

	if t == nil {
		return tree
	}

	// if tree is not nil, which means it has already had a branch;
	curr := t

	// this where i always forget, very weak in loop structure
	for curr.RightBranch != nil {
		curr = curr.RightBranch
	}

	// so as soon it hits the tail node;
	curr.RightBranch = tree
	tree.LeftBranch = curr

	return t

}

// update operation in double linked list

func (t *newTree) updateDoubleLinkedList(val int, pos int) bool {
	// we cannot define the len of the linked list, because its not structure in the slices or arrays

	if pos < 0 || t == nil {
		return false
	}

	// if the position not in middle
	curr := t
	index := 0

	for curr.RightBranch != nil && index < pos {
		curr = curr.RightBranch
		index++
	}

	if curr == nil {
		return false
	}

	curr.Val = val

	return true
}

// delete operations in linked list

func (tree *newTree) deleteNode(pos int) bool {

	// need to have two pointer variable for this
	if pos <= 0 || tree == nil {
		return false // cannnot delete an empty tree
	}

	curr := tree
	index := 0

	for curr.RightBranch != nil && index < pos {
		curr = curr.RightBranch
		index++
	}

	if curr == nil {
		return false
	}
	prev := curr.LeftBranch
	next := curr.RightBranch

	prev.RightBranch = next
	if next != nil {
		next.LeftBranch = prev
	}
	return true

}

// weak point right now, getting mixed up the if and for loop, very basic mistakes
// weak at handling the edge cases;

// now lets got to the binary tree;
// then will come recursions;
// then will come, hash table, maps, and graphs;

// single linked list

type singleLinkList struct {
	Val  int
	Next *singleLinkList
}

func (sl *singleLinkList) createSingleNode(val int) *singleLinkList {
	newNode := &singleLinkList{Val: val}

	if sl == nil {
		return newNode
	}

	// if head node is not empty or nil
	curr := sl

	for curr.Next != nil {
		curr = curr.Next
	}

	curr.Next = newNode
	return sl

}

func (sl *singleLinkList) updateSingleLinkedNode(pos int, val int) *singleLinkList {

	if sl == nil || pos < 0 {
		return nil // so its telling, the tree itself is empty
	}

	curr := sl
	index := 0

	for curr.Next != nil && index < pos {
		curr = curr.Next
		index++
	}
	// i dont understand this edge cases
	if curr == nil {
		return nil
	}

	curr.Val = val

	return sl

}

func (sl *singleLinkList) deleteSingleLinkedNode(pos int) *singleLinkList {

	// can be first node;
	// middle node;
	// last node;

	if sl == nil && pos < 0 {
		return nil
	}

	curr := sl
	index := 0
	// head case

	// middle case; trick in this case is this one
	for curr.Next != nil && index < pos-1 {
		curr = curr.Next
		index++
	}

	// need different method of knowing how to devise algorithm;
	// and i am getting hanged of it, and pretty much enjoying it;

	curr.Next = curr.Next.Next
	return sl
	// tail cases

}

// okay now comes tree traversal methods
// and operations on tree methods; will be using loop for now, instead of the recursions;
// so the tree traveral is just the double linked list, if i am not wrong
// with the set of conditions

type newBStree struct {
	Val   int
	Left  *newBStree
	Right *newBStree
}

// how can we perform the operations here; right now no recursions

// create new binary tree;
func (bt *newBStree) createBStree(val int) *newBStree {
	// binary tree is something that it has two child node atleast;
	// not a binary search tree;
	newTree := &newBStree{Val: val}
	if bt == nil {
		return newTree
	}

	// the tree has already the node; how would it go;
	// so this depends on the traversal methods;

	// here is my approach, insert the newnode, at where the child node nil comes first
	// so now how we would read the node;
	// so now we have to use queue data structure

	curr := bt

	for curr.Left != nil {
		curr = curr.Left
	}

	curr.Left = newTree

	return bt

}

func (bt *newBStree) createWithQueue(val int) *newBStree {

	// very simple concepts;

	// its all about managing the state of the function;
	// very simple but very powerful concepts;
	newTree := &newBStree{Val: val}

	if bt == nil {
		return newTree
	}

	// will be going as the level order traversal using the queue

	queue := []*newBStree{bt} // there should be a match between what you are going to store
	// and what is getting stored; simple concepts, but forgets all the time;
	for len(queue) > 0 {
		// take out the value;
		curr := queue[0]
		queue = queue[1:]
		// search for left nil tree
		if curr.Left == nil {
			curr.Left = newTree
		}

		queue = append(queue, curr.Left)
		// search for right nil tree

		if curr.Right == nil {
			curr.Right = newTree
		}
		queue = append(queue, curr.Right)

		// which ever found first, will inserted there;
		// very simple concepts
	}
	return bt

}

// wrong implementation;
// func (bst *newBStree) deleteNode(target int) *newBStree {
// 	// if given val has the value of node equal, then delete the node and return the tree;

// 	if bst == nil {
// 		return nil
// 	}

// 	queue := []*newBStree{bst}

// 	for len(queue) > 0 {
// 		curr := queue[0]
// 		queue = queue[1:]
// 		if curr.Left.Val == val {
// 			// delete this node, but will be much more complicated, and will end up
// 			for curr.Right != nil {
// 				curr = curr.Right
// 			}
// 			curr.Left.Val = curr.Right.Val
// 		}

// 		if curr.Right.Val == val {
// 			for curr.Right != nil {
// 				curr = curr.Right
// 			}
// 			// state getting mixed up
// 			curr.Right.Val = curr.Right.Val

// 		}

// 		queue = append(queue)
// 	}

// 	return bst

// }

// did not got this logic, hope it will catches up to me, as i run forward
func (bt *newBStree) deleteNode(target int) *newBStree {
	if bt == nil {
		return nil
	}

	// if tree only has one node, and it matches the target
	// edge cases;
	if bt.Left == nil && bt.Right == nil {
		if bt.Val == target {
			return nil
		}

		return bt
	}

	queue := []*newBStree{bt}
	var curr *newBStree
	var targetNode *newBStree

	for len(queue) > 0 {
		curr = queue[0]
		queue = queue[1:]

		if curr.Val == target {
			targetNode = curr
		}

		if curr.Left != nil {
			queue = append(queue, curr.Left)
		}
		if curr.Right != nil {
			queue = append(queue, curr.Right)
		}

	}

	if targetNode == nil {
		return bt
	}

	targetNode.Val = curr.Val

	queue2 := []*newBStree{bt}
	for len(queue2) > 0 {
		currNode := queue2[0]

		queue2 = queue2[1:]

		if currNode.Left != nil {
			if currNode == curr {
				currNode.Left = nil

			}
			queue2 = append(queue2, currNode.Left)
		}

		if currNode.Right != nil {
			if currNode == curr {
				currNode.Right = nil
			}
			queue2 = append(queue2, curr.Right)
		}
	}
	return bt

}

func (bt *newBStree) updateNode(target int, val int) *newBStree {
	// find the tree with the target, then if found replace with the val in a unqiue tree
	if bt == nil {
		return nil // that means no tree
	}

	queue := []*newBStree{bt}

	// will be searching by level order
	for len(queue) > 0 {
		currNode := queue[0]
		queue = queue[1:]

		if currNode.Val == target {
			// do something here
			currNode.Val = val
			return bt

		}

		if currNode.Left != nil {
			queue = append(queue, currNode.Left)
		}
		if currNode.Right != nil {
			queue = append(queue, currNode.Right)
		}
	}
	return bt
}

// how can we read this node, reading the node will be using the traversal methods

// for now lets forget the recursion method , will be using the loop instead;
func (bt *newBStree) preorderTraversal() *newBStree {
	// here will be using the stack
	// root // left // right
	if bt == nil {
		return nil
	}
	stack := []*newBStree{bt}

	if len(stack) > 0 {
		curr := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// 2. Process Root
		fmt.Print(curr.Val, " ")

		// 3. Push Right FIRST so Left is popped first
		if curr.Right != nil {
			stack = append(stack, curr.Right)
		}
		if curr.Left != nil {
			stack = append(stack, curr.Left)
		}
	}

	return bt
}

func (bt *newBStree) inorderTraversal() *newBStree {
	// left // root // right
	if bt == nil {
		return nil
	}

	// if is like yes or no, does not give much more than that, maybe we can say its uncle of bool
	stack := []*newBStree{bt}

	for len(stack) > 0 {
		currNode := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if currNode.Left != nil {
			stack = append(stack, currNode.Left)
		}
		fmt.Print(currNode.Val, "")

		if currNode.Right != nil {
			stack = append(stack, currNode.Right)
		}
	}
	return bt

}

func (bt *newBStree) postorderTraversal() *newBStree {
	// left // right // root
	if bt == nil {
		return nil
	}

	stack := []*newBStree{bt}

	for len(stack) > 0 {
		currNode := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if currNode.Left != nil {
			stack = append(stack, currNode.Left)
		}
		if currNode.Right != nil {
			stack = append(stack, currNode.Right)
		}
		fmt.Println(currNode.Val, "")
	}
	return bt

}

// queue and stack only deeps on where you are poping the element from;

func (bt *newBStree) levelorderTraversal() *newBStree {
	// here will be using the queue
	if bt == nil {
		return nil
	}

	queue := []*newBStree{bt}

	for len(queue) > 0 {
		currNode := queue[0]
		queue = queue[1:]

		fmt.Print(currNode.Val)
		if currNode.Left != nil {
			queue = append(queue, currNode.Left)
		}
		if currNode.Right != nil {
			queue = append(queue, currNode.Right)
		}
	}
	return bt

}

// that is fun and interesting things to implement in go;
// next wanted to solve some problems in hash table, map, and graph;

// now its time to look into the binary search tree, very interesting concepts
// and cool to implement;

type binaryTree struct {
	Val   int
	Left  *binaryTree
	Right *binaryTree
}

func (bst *binaryTree) createBinaryTree(val int) *binaryTree {
	// binaryTree => val, left, right

	// binary tree rule, left < root > right;
	newNode := &binaryTree{Val: val}
	if bst == nil {
		return &binaryTree{Val: val}
	}
	curr := bst
	// brain got stucked, haha
	// insert at the left node tree of the root
	for {
		if curr.Val < val {
			if curr.Left == nil {
				curr.Left = newNode
				break
			}
			curr = curr.Left
		} else {
			if curr.Right == nil {
				curr.Right = newNode
				break
			}
			curr = curr.Right
		}

	}

	return bst
}

// need to complete this crud operation today;
// lock in for next 1 hour, best time to code and analyse
func (bst *binaryTree) updateBinaryTree(target, val int) *binaryTree {
	// given it is the unqiue tree
	if bst == nil {
		return nil
	}

	// if target == rootNode, this is the root node update
	if bst.Val == target {
		bst.Val = val
		return bst
	}

	// if target is below the root node;
	// check if target is less or more than root, less, search left side. if not search right side

	curr := bst
	for {
		if curr.Val == target {
			curr.Val = val
			break
		}
		if target < curr.Val {
			curr = curr.Left
		} else {
			curr = curr.Right
		}
	}
	return bst
}

// this is bit tricky then i thought
// func (bst *binaryTree) deleteBinaryTree(target int) *binaryTree {
// 	if bst == nil {
// 		return nil // nothing to delete from here;
// 	}
// 	// how the delete works;
// 	curr := bst

// 	for {
// 		if curr.Val == target {

// 			// which means node to delete is being found

// 		}

// 		if curr.Val < target {
// 			curr = curr.Left
// 		} else {
// 			curr = curr.Right
// 		}
// 	}

// 	return nil
// }

// i know how does this code works, but got confused over something that does not make
// sense to me, why only the left most child being called;
func (bst *binaryTree) deleteBinaryTree(target int) *binaryTree {
	var parent *binaryTree
	curr := bst

	for curr != nil && curr.Val != target {
		parent = curr
		if target < curr.Val {
			curr = curr.Left
		} else {
			curr = curr.Right
		}
	}
	// as soon the target has been found, it will jump out of the loop
	if curr == nil {
		return bst // that means, target is not found
	}

	if curr.Left != nil && curr.Right != nil {
		succParent := curr
		succ := curr.Right
		if succ.Left != nil {
			succParent = succ
			succ = succ.Left
		}
		curr.Val = succ.Val
		curr = succ
		parent = succParent
	}

	var child *binaryTree

	if curr.Left != nil {
		child = curr.Left
	} else {
		child = curr.Right
	}

	if parent == nil {
		return child
	}

	if parent.Left == curr {
		parent.Left = child
	} else {
		parent.Right = child
	}
	return bst
}

// rotation types for the balanced binary tree, right now it does not take into that account;
// then comes recursions for the tree

// need to have recursion now;
// recursion works on the stack call, now my questions is how can we combine this two into one
// and make it work
// the element and ability to combine small piece to solve bigger problems is what
// makes fun and interesting in computer science

// traversal methods using recursions seems be easy
// what are we trying to traverse; okay lets say tree
func recursInorderTree(root *binaryTree) {
	if root == nil {
		return
	}

	recursInorderTree(root.Left)
	fmt.Println(root.Val, "")
	recursInorderTree(root.Right)
}

func recursPreOrderTree(root *binaryTree) {
	if root == nil {
		return
	}

	fmt.Println(root.Val, "")
	recursPreOrderTree(root.Left)
	recursPreOrderTree(root.Right)
}

func recursPostOrderTree(root *binaryTree) {
	if root == nil {
		return
	}

	recursPostOrderTree(root.Left)
	recursPostOrderTree(root.Right)
	fmt.Println(root.Val, "")
}

// okay now, its time to combine the ideas from small pieces that i have learned and
// put into the good use

