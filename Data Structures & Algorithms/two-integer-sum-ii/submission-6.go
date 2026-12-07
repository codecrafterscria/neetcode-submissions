func twoSum(numbers []int, target int) []int {
	// 1. important: the response must be 1-indexed
	// 2. the input array is sorted
	// 3. index 1 must be smaller than index 2
	// 4. index 1 and 2 cannot be equal (can't use the same element twice)
	// 5. there will always be exactly one valid solution
	// 6. The solution must use O(1)

	// test case: [1, 2, 3, 4] -> 3: numbers[0] + numbers[1] = 1 + 2 = 3 = target -> return [1, 2]

	left := 0 // 0 | 0
	right := len(numbers) - 1 // 3 | 2 | 1
	for left < right { // 0 < 3 -> true | 0 < 2 -> true | 0 < 1 -> true
		sum := numbers[left] + numbers[right] // 1 + 4 = 5 | 1 + 3 = 4 | 1 + 2 = 3
		if sum > target { // 5 > 3 -> true | 4 > 3 -> true | 3 > 3 -> false
			right--	
		} else if sum < target { // 3 < 3 -> false
			left++	
		} else {
			return []int{left+1,right+1} // [0 + 1, 1 + 1]  = [1, 2]
		}
	}
	return nil
}
