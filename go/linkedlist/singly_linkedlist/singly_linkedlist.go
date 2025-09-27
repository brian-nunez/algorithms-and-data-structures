package singly_linkedlist

import "errors"

var ErrIndexOutOfRange = errors.New("index out of range")

type Node[T comparable] struct {
	Next  *Node[T]
	Value T
}

type SinglyLinkedList[T comparable] struct {
	Head *Node[T]
}

func (list *SinglyLinkedList[T]) AddToHead(value T) {
	node := &Node[T]{
		Value: value,
		Next:  list.Head,
	}

	list.Head = node
}

func (list *SinglyLinkedList[T]) AddToTail(value T) {
	node := &Node[T]{
		Value: value,
		Next:  nil,
	}

	if list.Head == nil {
		list.Head = node
		return
	}

	current := list.Head
	for current.Next != nil {
		current = current.Next
	}

	current.Next = node
}

func (list *SinglyLinkedList[T]) InsertAt(index int, value T) error {
	if index < 0 || (index > 0 && list.Head == nil) {
		return ErrIndexOutOfRange
	}

	if index == 0 {
		list.AddToHead(value)
		return nil
	}

	current := list.Head
	for i := 0; current != nil && i < index-1; i++ {
		current = current.Next
	}

	if current == nil {
		return ErrIndexOutOfRange
	}
	node := &Node[T]{
		Value: value,
		Next:  current.Next,
	}

	current.Next = node
	return nil
}

func (list *SinglyLinkedList[T]) InsertAfter(node *Node[T], value T) {
	if node == nil {
		return
	}

	newNode := &Node[T]{
		Value: value,
		Next:  node.Next,
	}

	node.Next = newNode
}

func (list *SinglyLinkedList[T]) RemoveHead() {
	if list.Head == nil {
		return
	}

	list.Head = list.Head.Next
}

func (list *SinglyLinkedList[T]) RemoveAfter(node *Node[T]) {
	if node == nil {
		return
	}

	if node.Next == nil {
		return
	}

	node.Next = node.Next.Next
}

func (list *SinglyLinkedList[T]) RemoveValue(value T) {
	if list.Head == nil {
		return
	}

	proxy := &Node[T]{
		Next: list.Head,
	}

	current := proxy
	for current.Next != nil {
		if current.Next.Value == value {
			current.Next = current.Next.Next
			break
		}
		current = current.Next
	}
	list.Head = proxy.Next
}

func (list *SinglyLinkedList[T]) Find(value T) *Node[T] {
	current := list.Head

	for current != nil {
		if current.Value == value {
			return current
		}
		current = current.Next
	}

	return nil
}

func (list *SinglyLinkedList[T]) IsEmpty() bool {
	return list.Size() == 0
}

func (list *SinglyLinkedList[T]) Size() int {
	count := 0

	current := list.Head
	for current != nil {
		current = current.Next
		count++
	}

	return count
}

func (list *SinglyLinkedList[T]) Clear() {
	list.Head = nil
}
