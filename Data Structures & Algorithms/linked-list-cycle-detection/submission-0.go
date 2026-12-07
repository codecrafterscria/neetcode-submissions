/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func hasCycle(head *ListNode) bool {
	members := map[*ListNode]bool{}
	for head != nil {
		if _, ok := members[head]; ok {
			return true
		}
		members[head] = true
		head = head.Next
	}
	return false
}
