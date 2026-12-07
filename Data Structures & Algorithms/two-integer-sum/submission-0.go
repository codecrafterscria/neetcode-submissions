func twoSum(nums []int, target int) []int {
    solutionMap := make(map[int]int, len(nums))

	for i, num := range nums {
		solutionMap[target - num] = i
	}

	for j, num := range nums {
		if i, ok := solutionMap[num]; ok && i != j {
			return []int{j, i}
		}
	}
	return nil
}
