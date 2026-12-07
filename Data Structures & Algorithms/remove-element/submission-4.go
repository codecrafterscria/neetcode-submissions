func removeElement(nums []int, val int) int {
	l := 0
	r := len(nums)
	for l < r {
		if nums[l] == val {
			r--
			nums[l] = nums[r]
		} else {
			l++
		}
	}
	return r
}
