type MinStack struct {
	values []int
}

func Constructor() MinStack {
	return MinStack{
		values: []int{},
	}
}

func (this *MinStack) Push(val int) {
	this.values = append(this.values, val)
}

func (this *MinStack) Pop() {
	this.values = this.values[:len(this.values)-1]
}

func (this *MinStack) Top() int {
	return this.values[len(this.values)-1]
}

func (this *MinStack) GetMin() int {
	min := this.values[0]
	for i := 1; i < len(this.values); i++ {
		if this.values[i] < min {
			min = this.values[i]
		}
	}
	return min
}
