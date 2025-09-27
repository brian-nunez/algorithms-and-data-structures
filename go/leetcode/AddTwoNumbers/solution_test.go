package addtwonumbers_test

import (
	"reflect"
	"testing"

	addtwonumbers "github.com/brian-nunez/algorithms-and-data-structures/leetcode/AddTwoNumbers"
)

func sliceToList(s []int) *addtwonumbers.ListNode {
	dummy := &addtwonumbers.ListNode{}
	current := dummy
	for _, v := range s {
		current.Next = &addtwonumbers.ListNode{Val: v}
		current = current.Next
	}
	return dummy.Next
}

func listToSlice(l *addtwonumbers.ListNode) []int {
	var result []int
	for l != nil {
		result = append(result, l.Val)
		l = l.Next
	}
	return result
}

func TestAddTwoNumbers(t *testing.T) {
	tests := []struct {
		name         string
		l1, l2, want []int
	}{
		{
			name: "simple case with no carry",
			l1:   []int{2, 4, 3},
			l2:   []int{5, 6, 4},
			want: []int{7, 0, 8},
		},
		{
			name: "different lengths with carry",
			l1:   []int{9, 9, 9},
			l2:   []int{1},
			want: []int{0, 0, 0, 1},
		},
		{
			name: "single digit plus single digit with carry",
			l1:   []int{5},
			l2:   []int{5},
			want: []int{0, 1},
		},
		{
			name: "all zeros",
			l1:   []int{0},
			l2:   []int{0},
			want: []int{0},
		},
		{
			name: "longer number in second list",
			l1:   []int{1},
			l2:   []int{9, 9, 9, 9},
			want: []int{0, 0, 0, 0, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l1 := sliceToList(tt.l1)
			l2 := sliceToList(tt.l2)
			got := addtwonumbers.Solution(l1, l2)
			gotSlice := listToSlice(got)

			if !reflect.DeepEqual(gotSlice, tt.want) {
				t.Errorf("addTwoNumbers(%v, %v) = %v; want %v", tt.l1, tt.l2, gotSlice, tt.want)
			}
		})
	}
}
