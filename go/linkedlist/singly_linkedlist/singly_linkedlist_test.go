package singly_linkedlist

import (
	"testing"
)

func TestAddToHead(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToHead(1)
	if list.IsEmpty() {
		t.Error("AddToHead failed: list should not be empty")
	}
	if list.Size() != 1 {
		t.Errorf("AddToHead failed: expected size 1, got %d", list.Size())
	}
	if node := list.Find(1); node == nil {
		t.Error("AddToHead failed: value 1 not found in list")
	}
}

func TestAddToTail_EmptyList(t *testing.T) {
	list := SinglyLinkedList[int]{}

	list.AddToTail(1)

	if list.Head == nil {
		t.Error("AddToTail failed: list head should not be nil")
	}
	if list.Head.Value != 1 {
		t.Errorf("AddToTail failed: expected head value 1, got %d", list.Head.Value)
	}
	if list.Head.Next != nil {
		t.Error("AddToTail failed: head's next should be nil for a single element")
	}
}

func TestAddToTail_NonEmptyList(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToTail(1)
	list.AddToTail(2)

	if list.Head == nil || list.Head.Next == nil || list.Head.Next.Value != 2 {
		t.Error("AddToTail failed: second node is incorrect or not added")
	}
}

func TestAddToTail_MultipleItems(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToTail(1)
	list.AddToTail(2)
	list.AddToTail(3)

	current := list.Head
	expectedValues := []int{1, 2, 3}
	for i, expected := range expectedValues {
		if current == nil {
			t.Fatalf("AddToTail failed: got nil at position %d, expecting value %d", i, expected)
		}
		if current.Value != expected {
			t.Errorf("AddToTail failed: expected value %d at position %d, got %d", expected, i, current.Value)
		}
		current = current.Next
	}
	if current != nil {
		t.Error("AddToTail failed: list longer than expected")
	}
}

func TestAddToTail_MultipleCalls(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToTail(1)
	list.AddToTail(2)
	list.AddToTail(3)

	current := list.Head
	values := []int{1, 2, 3}
	for _, value := range values {
		if current == nil {
			t.Fatal("AddToTail failed: list terminated early")
		}
		if current.Value != value {
			t.Errorf("Expected value %d, but got %d", value, current.Value)
		}
		current = current.Next
	}
}

func TestInsertAt(t *testing.T) {
	list := SinglyLinkedList[int]{}

	if err := list.InsertAt(0, 1); err != nil {
		t.Errorf("InsertAt failed: %v", err)
	}
	if list.Size() != 1 {
		t.Errorf("InsertAt failed: expected size 1, got %d", list.Size())
	}

	if err := list.InsertAt(1, 2); err != nil {
		t.Errorf("InsertAt failed: %v", err)
	}
	if list.Size() != 2 {
		t.Errorf("InsertAt failed: expected size 2, got %d", list.Size())
	}
	if node := list.Find(2); node == nil || node.Value != 2 {
		t.Error("InsertAt failed: value 2 not found at the correct position")
	}

	if node := list.Find(1); node == nil || node.Value != 1 {
		t.Error("InsertAt failed: value 1 not found at the correct position")
	} else if node.Next.Value != 2 {
		t.Error("InsertAt failed: order is not maintained")
	}
}

func TestInsertAt_Head(t *testing.T) {
	list := SinglyLinkedList[int]{}
	err := list.InsertAt(0, 1)

	if err != nil {
		t.Errorf("InsertAt failed: %v", err)
	}
	if list.Head == nil || list.Head.Value != 1 {
		t.Errorf("InsertAt failed: expected head value 1, got %v", list.Head)
	}
}

func TestInsertAt_Middle(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToTail(1)
	list.AddToTail(3)
	err := list.InsertAt(1, 2)

	if err != nil {
		t.Errorf("InsertAt failed: %v", err)
	}

	values := []int{1, 2, 3}
	current := list.Head
	for _, expected := range values {
		if current == nil || current.Value != expected {
			t.Errorf("InsertAt failed: expected value %d, got %v", expected, current)
		}
		current = current.Next
	}
}

func TestInsertAt_Tail(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToTail(1)
	list.AddToTail(2)
	err := list.InsertAt(2, 3)

	if err != nil {
		t.Errorf("InsertAt failed: %v", err)
	}

	last := list.Head
	for last.Next != nil {
		last = last.Next
	}

	if last == nil || last.Value != 3 {
		t.Errorf("InsertAt failed: expected tail value 3, got %v", last)
	}
}

func TestInsertAt_OutOfRange(t *testing.T) {
	list := SinglyLinkedList[int]{}

	err := list.InsertAt(1, 1)
	if err == nil {
		t.Error("InsertAt should fail for out-of-range index")
	}

	list.AddToTail(1)
	list.AddToTail(2)

	err = list.InsertAt(5, 3)
	if err == nil {
		t.Error("InsertAt should fail for out-of-range index")
	}
}

func TestInsertAt_NegativeIndex(t *testing.T) {
	list := SinglyLinkedList[int]{}

	err := list.InsertAt(-1, 1)
	if err == nil {
		t.Error("InsertAt should fail for negative index")
	}
}

func TestInsertAfter(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToHead(1)
	node := list.Find(1)
	if node != nil {
		list.InsertAfter(node, 2)
		if list.Size() != 2 {
			t.Errorf("InsertAfter failed: expected size 2, got %d", list.Size())
		}
		node2 := list.Find(2)
		if node2 == nil || node2.Value != 2 {
			t.Error("InsertAfter failed: value 2 not inserted correctly")
		}
	} else {
		t.Error("Setup failed: could not find initial node to insert after")
	}
}

func TestInsertAfter_NoHead(t *testing.T) {
	list := SinglyLinkedList[int]{}
	if list.Size() != 0 {
		t.Errorf("InsertAfter failed: expected size 0, got %d", list.Size())
	}
	list.InsertAfter(nil, 1)
	if list.Size() != 0 {
		t.Errorf("InsertAfter failed: expected size 0, got %d", list.Size())
	}
}

func TestRemoveHead(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToHead(1)
	list.RemoveHead()
	if !list.IsEmpty() {
		t.Error("RemoveHead failed: list should be empty")
	}
	if list.Size() != 0 {
		t.Errorf("RemoveHead failed: expected size 0, got %d", list.Size())
	}
}

func TestRemoveHead_NoHead(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.RemoveHead()
	if !list.IsEmpty() {
		t.Error("RemoveHead failed: list should be empty")
	}
	if list.Size() != 0 {
		t.Errorf("RemoveHead failed: expected size 0, got %d", list.Size())
	}
}

func TestRemoveAfter(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToHead(3)
	list.AddToHead(2)
	list.AddToHead(1)

	node2 := list.Find(2)

	if node2 != nil {
		list.RemoveAfter(node2)
		if list.Size() != 2 {
			t.Errorf("RemoveAfter failed: expected size 2, got %d", list.Size())
		}
		if list.Find(3) != nil {
			t.Error("RemoveAfter failed: node with value 3 should be removed")
		}
	} else {
		t.Error("Setup failed: could not find node with value 2 to remove after")
	}

	node1 := list.Find(1)
	if node1 != nil {
		list.RemoveAfter(node1)

		if list.Size() != 1 {
			t.Errorf("RemoveAfter incorrect size after attempting to remove after the last node, expected size 1, got %d", list.Size())
		}
	} else {
		t.Error("Setup failed: could not find node with value 1 to remove after")
	}

	emptyList := SinglyLinkedList[int]{}

	emptyList.RemoveAfter(nil)

	if emptyList.Size() != 0 {
		t.Error("RemoveAfter failed on empty list: list should be empty")
	}
}

func TestRemoveAfter_OneElement(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToHead(1)

	node := list.Find(1)

	if node != nil {
		list.RemoveAfter(node)
		if list.Size() != 1 {
			t.Errorf("RemoveAfter failed: expected size 1, got %d", list.Size())
		}
	} else {
		t.Error("Setup failed: could not find node with value 2 to remove after")
	}
}

func TestRemoveValue(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToHead(1)
	list.AddToTail(2)
	if list.Size() != 2 {
		t.Errorf("RemoveValue failed: expected size 2, got %d", list.Size())
	}

	list.RemoveValue(1)
	if node := list.Find(1); node != nil {
		t.Error("RemoveValue failed: value 1 should be removed")
	}
	if list.Size() != 1 {
		t.Errorf("RemoveValue failed: expected size 1, got %d", list.Size())
	}
}

func TestRemoveValue_EmptyList(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.RemoveValue(1)

	if list.Head != nil {
		t.Error("RemoveValue failed: list should remain empty")
	}
}

func TestRemoveValue_RemoveHead(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToTail(1)
	list.AddToTail(2)
	list.RemoveValue(1)

	if list.Head == nil || list.Head.Value != 2 {
		t.Errorf("RemoveValue failed: expected head value 2, got %v", list.Head)
	}
}

func TestRemoveValue_RemoveMiddle(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToTail(1)
	list.AddToTail(2)
	list.AddToTail(3)
	list.RemoveValue(2)

	if list.Size() != 2 {
		t.Errorf("RemoveValue failed: expected size 2, got %d", list.Size())
	}

	values := []int{1, 3}
	current := list.Head
	for _, expected := range values {
		if current == nil || current.Value != expected {
			t.Errorf("RemoveValue failed: expected value %d, got %v", expected, current)
		}
		current = current.Next
	}
}

func TestRemoveValue_RemoveTail(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToTail(1)
	list.AddToTail(2)
	list.RemoveValue(2)

	if list.Size() != 1 {
		t.Errorf("RemoveValue failed: expected size 1, got %d", list.Size())
	}
	if list.Head == nil || list.Head.Value != 1 {
		t.Errorf("RemoveValue failed: expected head value 1, got %v", list.Head)
	}
}

func TestRemoveValue_NonExistent(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToTail(1)
	list.AddToTail(2)
	list.RemoveValue(3)

	if list.Size() != 2 {
		t.Errorf("RemoveValue changed list size incorrectly: expected 2, got %d", list.Size())
	}
}

func TestFind(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToHead(3)
	node := list.Find(3)
	if node == nil || node.Value != 3 {
		t.Error("Find failed: value 3 should be found")
	}
}

func TestIsEmpty(t *testing.T) {
	list := SinglyLinkedList[int]{}
	if !list.IsEmpty() {
		t.Error("IsEmpty failed: list should be empty")
	}
	list.AddToHead(1)
	if list.IsEmpty() {
		t.Error("IsEmpty failed: list should not be empty")
	}
}

func TestSize(t *testing.T) {
	list := SinglyLinkedList[int]{}
	if list.Size() != 0 {
		t.Errorf("Size failed: expected size 0, got %d", list.Size())
	}
	list.AddToHead(1)
	if list.Size() != 1 {
		t.Errorf("Size failed: expected size 1, got %d", list.Size())
	}
}

func TestClear(t *testing.T) {
	list := SinglyLinkedList[int]{}
	list.AddToHead(1)
	list.AddToTail(2)
	list.Clear()
	if !list.IsEmpty() {
		t.Error("Clear failed: list should be empty")
	}
	if list.Size() != 0 {
		t.Errorf("Clear failed: expected size 0, got %d", list.Size())
	}
}
