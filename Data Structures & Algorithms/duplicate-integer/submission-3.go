func hasDuplicate(nums []int) bool {
	nm := make(map[int]bool, len(nums))

	for i := 0; i < len(nums); i++ {
		if _, ok := nm[nums[i]]; ok {
			return true
		}
		nm[nums[i]] = true
	}
	return false
}
