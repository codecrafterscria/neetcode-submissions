func longestConsecutive(nums []int) int {
	if len(nums) <= 1 { // 0 = 0, 1 = 1
		return len(nums)
	}

	nm := make(map[int]bool, len(nums))

	for _, num := range nums {
		nm[num] = true	
	}


	longest := 0
	for num, _ := range nm {
		if !nm[num - 1] {
			length := 1
			for {
				if nm[num+length] {
					length++
				} else {
					break
				}
			}
			if length > longest {
				longest = length
			}
		}
	}

	return longest
}
