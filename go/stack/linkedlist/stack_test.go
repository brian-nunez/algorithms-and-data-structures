package stack_test

import (
	"testing"

	stack "github.com/brian-nunez/algorithms-and-data-structures/stack/linkedlist"
)

type Item struct {
	Name string
}

func Test_Stack_Push(t *testing.T) {
	stack := stack.New[Item]()

	if length := stack.Length(); length != 0 {
		t.Errorf("got %d, expected %d", length, 0)
	}

	item1 := Item{
		Name: "Brian",
	}
	stack.Push(item1)

	if length := stack.Length(); length != 1 {
		t.Errorf("got %d, expected %d", length, 1)
	}

	item2 := Item{
		Name: "Jay",
	}
	stack.Push(item2)

	if length := stack.Length(); length != 2 {
		t.Errorf("got %d, expected %d", length, 2)
	}
}

func Test_Stack_Peek(t *testing.T) {
	stack := stack.New[Item]()

	val, found := stack.Peek()

	var zeroValue Item

	if found {
		t.Errorf("got %v, expected %v", found, false)
	}

	if val != zeroValue {
		t.Errorf("got %v, expected %v", val, zeroValue)
	}

	item1 := Item{
		Name: "Brian",
	}
	stack.Push(item1)

	val, found = stack.Peek()

	if found != true {
		t.Errorf("got %v, expected %v", found, true)
	}

	if val != item1 {
		t.Errorf("got %v, expected %v", val, item1)
	}
}

func Test_Stack_Pop(t *testing.T) {
	stack := stack.New[Item]()

	val, found := stack.Pop()

	var zeroValue Item

	if val != zeroValue {
		t.Errorf("got %v, expected %v", val, zeroValue)
	}

	if found {
		t.Errorf("got %v, expected %v", found, false)
	}

	item1 := Item{
		Name: "Brian",
	}
	stack.Push(item1)
	item2 := Item{
		Name: "Jay",
	}
	stack.Push(item2)

	val, found = stack.Pop()

	if val != item2 {
		t.Errorf("got %v, expected %v", val, item2)
	}

	if found != true {
		t.Errorf("got %v, expected %v", found, false)
	}

	val, found = stack.Pop()

	if val != item1 {
		t.Errorf("got %v, expected %v", val, item1)
	}

	if found != true {
		t.Errorf("got %v, expected %v", found, false)
	}
}
