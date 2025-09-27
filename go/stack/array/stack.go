package stack

type Stack[T comparable] struct {
	items []T
}

func New[T comparable]() *Stack[T] {
	return &Stack[T]{
		items: []T{},
	}
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (item T, found bool) {
	if len(s.items) == 0 {
		return item, false
	}

	lastItemIndex := len(s.items) - 1
	removedItem := s.items[lastItemIndex]
	s.items = s.items[:lastItemIndex]

	return removedItem, true
}

func (s *Stack[T]) Peek() (item T, found bool) {
	if len(s.items) == 0 {
		return item, false
	}

	return s.items[len(s.items)-1], true
}

func (s *Stack[T]) Length() int {
	return len(s.items)
}
