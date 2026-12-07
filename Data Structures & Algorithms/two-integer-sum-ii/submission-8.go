func twoSum(numbers []int, target int) []int {
	l := 0
	r := len(numbers) - 1

	for l < r {
		if numbers[l] + numbers[r] > target {
			r--
		} else if numbers[l] + numbers[r] < target{
			l++
		} else  if numbers[l] + numbers[r] == target {
			return []int{l+1, r+1}
		}
	}
	return nil
}
