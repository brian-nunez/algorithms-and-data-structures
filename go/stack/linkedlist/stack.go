package stack

type Stack[T any] struct {
	head   *Node[T]
	length int
}

type Node[T any] struct {
	previous *Node[T]
	value    T
}

func New[T any]() *Stack[T] {
	return &Stack[T]{
		head:   nil,
		length: 0,
	}
}

func (s *Stack[T]) Length() int {
	return s.length
}

func (s *Stack[T]) Peek() (T, bool) {
	if s.head == nil {
		var zero T
		return zero, false
	}
	return s.head.value, true
}

func (s *Stack[T]) Pop() (item T, found bool) {
	if s.length == 0 {
		return item, false
	}

	s.length = s.length - 1
	curr := s.head
	s.head = s.head.previous

	return curr.value, true
}

func (s *Stack[T]) Push(item T) {
	current := &Node[T]{
		previous: s.head,
		value:    item,
	}

	s.length += 1
	s.head = current
}
