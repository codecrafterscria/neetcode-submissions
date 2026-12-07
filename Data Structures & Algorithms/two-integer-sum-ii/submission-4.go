func twoSum(numbers []int, target int) []int {
	if len(numbers)	<= 2 {
		return []int{1, 2}
	}
	for i := 0; i < len(numbers) - 1; i++ {
		t := target - numbers[i]

		low := i + 1
		high := len(numbers) - 1
		for low <= high {
			mid := low + (high-low) / 2

			if numbers[mid] == t {
				return []int{i+1, mid+1}	
			}
			if numbers[mid] < t {
				low = mid + 1
			} else {
				high = mid - 1
			}
		}
	}
	return nil
}
