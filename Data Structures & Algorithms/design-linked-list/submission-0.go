// Doubly linked list
type MyLinkedList struct {
	Left *ListNode
	Right *ListNode
}

type ListNode struct {
	Val int
	Next *ListNode
	Prev *ListNode
}

func Constructor() MyLinkedList {
	left := &ListNode{ Val: 0 }
	right := &ListNode { Val: 0 }
	left.Next = right
	right.Prev = left
	return MyLinkedList{
		Left: left,
		Right: right,
	}
}


func (this *MyLinkedList) Get(index int) int {
	cur := this.Left.Next
	for cur != nil && index > 0 {
		cur = cur.Next
		index -= 1	
	}

	if cur != nil  && cur != this.Right && index == 0 {
		return cur.Val
	}
	return -1
}


func (this *MyLinkedList) AddAtHead(val int)  {
	node := &ListNode{Val: val}
	next := this.Left.Next
	prev := this.Left

	prev.Next = node
	next.Prev = node
	node.Next = next
	node.Prev = prev
}


func (this *MyLinkedList) AddAtTail(val int)  {
	node := &ListNode{Val: val}
	next := this.Right
	prev := this.Right.Prev

	prev.Next = node
	next.Prev = node
	node.Next = next
	node.Prev = prev
}


func (this *MyLinkedList) AddAtIndex(index int, val int)  {
	cur := this.Left.Next

	for cur != nil && index > 0 {
		cur = cur.Next
		index -= 1
	}

	if cur != nil && index == 0 {
		node := &ListNode{Val: val}
		next := cur
		prev := cur.Prev

		prev.Next = node
		next.Prev = node
		node.Next = next
		node.Prev = prev
	}
}


func (this *MyLinkedList) DeleteAtIndex(index int)  {
	cur := this.Left.Next

	for cur != nil && index > 0 {
		cur = cur.Next
		index -= 1
	}
	if cur != nil && cur != this.Right && index == 0 {
		next := cur.Next
		prev := cur.Prev

		next.Prev = prev
		prev.Next = next
	}
}


/**
 * Your MyLinkedList object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Get(index);
 * obj.AddAtHead(val);
 * obj.AddAtTail(val);
 * obj.AddAtIndex(index,val);
 * obj.DeleteAtIndex(index);
 */