type MyLinkedList struct {
	Left *ListNode
	Right *ListNode
}

 type ListNode struct {
	Val int
	Next *ListNode
 }


func Constructor() MyLinkedList {
	left := &ListNode{Val: 0}
	right := &ListNode{Val: 0}
	left.Next = right
	return MyLinkedList{
		Left: left,
		Right: right,
	}
}


func (this *MyLinkedList) Get(index int) int {
	cur := this.Left.Next
	for cur != nil && index > 0 {
		cur = cur.Next
		index--
	}
	if cur != nil && cur != this.Right && index == 0 {
		return cur.Val
	}
	return -1
}


func (this *MyLinkedList) AddAtHead(val int)  {
   cur := this.Left.Next 

   node := &ListNode{Val: val, Next: cur}
   this.Left.Next = node
}


func (this *MyLinkedList) AddAtTail(val int)  {
	cur := this.Left.Next
	for cur.Next != this.Right {
		cur = cur.Next
	}
	node := &ListNode{Val: val, Next: this.Right}
	cur.Next = node
}


func (this *MyLinkedList) AddAtIndex(index int, val int)  {
	cur := this.Left.Next
	for cur != nil && index > 1 {
		cur = cur.Next
		index--
	}
	if cur != nil && cur != this.Right && index == 1 {
		node := &ListNode{Val: val, Next: cur.Next}
		cur.Next = node
	}
}


func (this *MyLinkedList) DeleteAtIndex(index int)  {
   cur := this.Left.Next 
   for cur != nil && index > 1 {
	cur = cur.Next
	index--
   }

   if cur != nil && cur != this.Right && index == 1 {
	if cur.Next != nil && cur.Next != this.Right {
		cur.Next = cur.Next.Next
	}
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