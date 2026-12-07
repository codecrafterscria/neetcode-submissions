/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {
	if head == nil {
		return nil
	}
	curr := head
	next := curr.Next
	curr.Next = nil
	for next != nil {
		oneAhead := next.Next
		next.Next = curr
		curr = next
		next = oneAhead
	}
	return curr
}
