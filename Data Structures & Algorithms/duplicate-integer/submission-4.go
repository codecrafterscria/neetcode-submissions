func hasDuplicate(nums []int) bool {
	m := map[int]bool{}

	for _, n := range nums {
		if _, ok := m[n]; !ok {
			m[n] = true
		} else {
			return true
		}
	}
	return false
}
