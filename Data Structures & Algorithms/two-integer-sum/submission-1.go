func twoSum(nums []int, target int) []int {
	nm := make(map[int]int, len(nums))

	for i, num := range nums {
		if idx, ok := nm[target-num]; ok {
			return []int{idx, i}
		}
		nm[num] = i
	}
	return []int{0, 2}
}
