func hasDuplicate(nums []int) bool {
    numM := make(map[int]bool, len(nums))
	for _, num := range nums {
		if _, ok := numM[num]; ok {
			return true
		}
		numM[num] = true
	}
	return false
}
