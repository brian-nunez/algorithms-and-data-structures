package binarysearch_test

import (
	"testing"

	binarysearch "github.com/brian-nunez/algorithms-and-data-structures/binary_search"
)

type Data[V any, T any, K any] struct {
	Original V
	Target   T
	Expected K
}

func Test_BinarySearch_Success(t *testing.T) {
	data := Data[[]int, int, int]{
		Original: []int{1, 2, 3, 4, 5, 6},
		Target:   3,
		Expected: 2,
	}

	val := binarysearch.BinarySearch(data.Original, data.Target)

	if val != data.Expected {
		t.Errorf("got %d, expected %d", val, data.Expected)
	}
}

func Test_BinarySearch_MoveRightPointer(t *testing.T) {
	data := Data[[]int, int, int]{
		Original: []int{1, 2, 3, 4, 4, 5, 5, 6},
		Target:   3,
		Expected: 2,
	}

	val := binarysearch.BinarySearch(data.Original, data.Target)

	if val != data.Expected {
		t.Errorf("got %d, expected %d", val, data.Expected)
	}
}

func Test_BinarySearch_Error(t *testing.T) {
	data := Data[[]int, int, int]{
		Original: []int{1, 2, 3, 4, 5, 6},
		Target:   7,
		Expected: -1,
	}

	val := binarysearch.BinarySearch(data.Original, data.Target)

	if val != data.Expected {
		t.Errorf("got %d, expected %d", val, data.Expected)
	}
}
