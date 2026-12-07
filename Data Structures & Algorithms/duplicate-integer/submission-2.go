func hasDuplicate(nums []int) bool {
	nm := map[int]bool{}

	for i := 0; i < len(nums); i++ {
		if _, ok := nm[nums[i]]; ok {
			return true
		}
		nm[nums[i]] = true
	}
	return false
}
