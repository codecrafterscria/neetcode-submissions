type LinkedList struct {
	Left *ListNode
	Right *ListNode
	Size int
}

type ListNode struct {
	Val int
	Next *ListNode
}

func NewLinkedList() *LinkedList {
	left := &ListNode{Val: 0}
	right := &ListNode{Val: 0}
	left.Next = right
	return &LinkedList{
		Left: left,
		Right: right,
		Size: 0,
	}
}

func (ll *LinkedList) Get(index int) int {
	cur := ll.Left.Next
	for cur != nil && index > 0 {
		cur = cur.Next
		index--
	}

	if cur != nil && index == 0 && cur != ll.Right {
		return cur.Val
	}

	return -1
}

func (ll *LinkedList) InsertHead(val int) {
	n := &ListNode{Val: val, Next: ll.Left.Next}
	ll.Left.Next = n
}

func (ll *LinkedList) InsertTail(val int) {
	cur := ll.Left

	for cur != nil && cur.Next != ll.Right {
		cur = cur.Next
	}
	n := &ListNode{Val: val, Next: ll.Right}
	cur.Next = n
}

func (ll *LinkedList) Remove(index int) bool {
	cur := ll.Left
	for cur != nil && index > 0 {
		cur = cur.Next
		index--
	}

	if cur != nil && cur.Next != nil && cur.Next != ll.Right {
		cur.Next = cur.Next.Next
		return true
	}
	return false
}

func (ll *LinkedList) GetValues() []int {
	res := []int{}

	cur := ll.Left.Next

	for cur != nil && cur != ll.Right {
		res = append(res, cur.Val)
		cur = cur.Next
	}

	return res
}
