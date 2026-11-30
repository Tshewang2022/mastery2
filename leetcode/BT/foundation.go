// need strong foundation, and still havent made good use  or has not got stronger
package main

import (
	"slices"
)

type stacks struct {
	items []int
}

type queues struct {
	items []int
}

// at very basic level computer programming is just
// your instruction => encoding(asscii || utf-8 encoding) -> binary

// so in terms of network=> binary ->  light signals(physical layers)

// so in very basic terms, how can we read from and write to the different locations

// Software at the most fundamental level is just a CRUD operations on memory
// all other is just noise for doing something efficiently and securely in the memory level

// grind the fundamentals

// add, update, delete
func arrOps() []int {
	var arr []int
	arr = append(arr, 1)
	arr = append(arr, 2)

	// update
	arr[0] = 2

	// delete
	arr = slices.Delete(arr, 1, 2)

	return arr
}

// linked list
// stack
// queue

// Linked list
type NodeStruct struct {
	Val  int
	Next *NodeStruct
}

type HeadNode struct {
	Head *NodeStruct
}

// linked list operation => insertNode, updateNode, deleteNode && readNode
func (root *NodeStruct) insertNode(t int) *NodeStruct {
	// prepare new node
	newNode := &NodeStruct{Val: t}

	// this is the head node, only if its root == nil
	if root == nil {
		root = newNode
	}

	// insert at the tail
	// navigating
	curr := root
	// this should navigating
	for curr.Next != nil {
		curr = curr.Next
	}
	root = newNode
	// insert at the head node
	return root
}

func (root *NodeStruct) updateNode(pos int, newVal int) bool {
	if pos < 0 {
		return false
	}

	curr := root
	index := 0

	for curr != nil {
		if index == pos {
			curr.Val = newVal
			return true
		}
		curr = curr.Next
		index++
	}
	return false
}

func (root *HeadNode) insertAtParticularPosition(pos, newVal int) bool {

	if pos < 0 {
		return false
	}
	newNode := &NodeStruct{Val: newVal}

	curr := root.Head
	index := 0
	if pos == 0 {
		newNode.Next = root.Head
		root.Head = newNode
		return true
	}

	for curr != nil && index < pos-1 {
		curr = curr.Next
		index++
	}

	if curr == nil {
		return false
	}

	newNode.Next = curr.Next
	curr.Next = newNode
	return true
}

// deleting the node

func (root *HeadNode) deleteAtParticularPosition(pos int) bool {

	if pos < 0 {
		return false
	}

	// head node
	if pos == 0 {
		root.Head = root.Head.Next
		return true
	}

	// middle node
	// travel through the node
	curr := root.Head
	index := 0

	for curr != nil && index < pos-1 {
		curr = curr.Next
		index++
	}

	if curr == nil || curr.Next == nil {
		return false
	}

	curr = curr.Next.Next
	return true

	// tail node

}

// implementing stack ad queue

// two leetcode problem every day from now on and rest working on the projects
// stack operation => crud operation
// queue operation => crud operation
// all the operations that we have in on the data structure we already had or trying to build that data

// structure
func (s *stacks) push(n int) {
	s.items = append(s.items, n)
}

func (s *stacks) pop() (bool, int) {
	// pop from the top
	if s == nil {
		return false, 0
	}

	top := len(s.items) - 1
	s.items = s.items[:len(s.items)-1]
	return true, top
}

func (s *stacks) peek() (bool, int) {
	if s == nil {
		return false, 0
	}
	top := s.items[len(s.items)-1]
	return true, top
}

// how can we perform the update operations;
func (s *stacks) updateTop(n int) bool {
	if s == nil {
		return false // cannot be updated
	}

	// simple logic but missed out
	s.items[len(s.items)-1] = n
	return true

}

// queue function=> crud operations
// queue, dequeue, size, isempty, rare, and back
func (q *queues) enqueue(n int) {
	//
	q.items = append(q.items, n)
}

func (q *queues) isempty() bool {

	return len(q.items) == 0

}

func (q *queues) dequeue() bool {
	if q.isempty() {
		return false
	}

	q.items = q.items[1:]

	return true

}
