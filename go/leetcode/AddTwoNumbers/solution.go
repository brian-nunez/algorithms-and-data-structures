package addtwonumbers

type ListNode struct {
	Val  int
	Next *ListNode
}

func Solution(l1 *ListNode, l2 *ListNode) *ListNode {
	dummy := new(ListNode)
	pointer := dummy

	carry := 0
	list1 := l1
	list2 := l2

	for list1 != nil || list2 != nil || carry > 0 {
		sum := carry

		if list1 != nil {
			sum += list1.Val
			list1 = list1.Next
		}

		if list2 != nil {
			sum += list2.Val
			list2 = list2.Next
		}

		carry = sum / 10
		node := &ListNode{
			Val: sum % 10,
		}
		pointer.Next = node
		pointer = pointer.Next
	}

	return dummy.Next
}
