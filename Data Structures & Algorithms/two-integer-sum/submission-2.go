func twoSum(nums []int, target int) []int {
	m := map[int]int{}

	for i, n := range nums {
		if idx, ok := m[target - n]; ok {
			return []int{idx, i}
		}
		m[n] = i
	}

	return nil
}
