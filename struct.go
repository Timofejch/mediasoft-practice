package main

import "fmt"

/* -------- STACK -------- */
type Stack struct {
	data []int
}

func (s *Stack) Push(v int) {
	s.data = append(s.data, v)
}

func (s *Stack) Pop() (int, bool) {
	if len(s.data) == 0 {
		return 0, false
	}
	last := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return last, true
}

func (s *Stack) Peek() (int, bool) {
	if len(s.data) == 0 {
		return 0, false
	}
	return s.data[len(s.data)-1], true
}

/* -------- QUEUE -------- */
type Queue struct {
	data []int
}

func (q *Queue) Enqueue(v int) {
	q.data = append(q.data, v)
}

func (q *Queue) Dequeue() (int, bool) {
	if len(q.data) == 0 {
		return 0, false
	}
	val := q.data[0]
	q.data = q.data[1:]
	return val, true
}

/* -------- Singly Linked List -------- */
type Node struct {
	value int
	next  *Node
}

type LinkedList struct {
	head *Node
}

func (l *LinkedList) Append(v int) {
	newNode := &Node{value: v}
	if l.head == nil {
		l.head = newNode
		return
	}
	cur := l.head
	for cur.next != nil {
		cur = cur.next
	}
	cur.next = newNode
}

func (l *LinkedList) ToSlice() []int {
	var res []int
	cur := l.head
	for cur != nil {
		res = append(res, cur.value)
		cur = cur.next
	}
	return res
}

func main() {
	s := Stack{}
	s.Push(10)
	s.Push(20)
	v, _ := s.Pop()
	fmt.Println("Stack pop:", v)

	q := Queue{}
	q.Enqueue(1)
	q.Enqueue(2)
	v2, _ := q.Dequeue()
	fmt.Println("Queue dequeue:", v2)

	list := LinkedList{}
	list.Append(5)
	list.Append(6)
	fmt.Println("List:", list.ToSlice())
}
