/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	if list1 == nil {
		return list2
	}
	if list2 == nil {
		return list1
	}
	var head *ListNode
	var curr *ListNode
	n1 := list1
	n2 := list2
	if n1.Val <= n2.Val {
		curr = n1
		n1 = n1.Next
	} else {
		curr = n2
		n2 = n2.Next
	}
	head = curr

	for n1 != nil && n2 != nil {
		if n1.Val <= n2.Val {
			curr.Next = n1
			n1 = n1.Next
		} else {
			curr.Next = n2
			n2 = n2.Next
		}
		curr = curr.Next
	}

	if n1 != nil {
		curr.Next = n1
	} else {
		curr.Next = n2
	}

	return head
}
