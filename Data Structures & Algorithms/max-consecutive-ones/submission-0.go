func findMaxConsecutiveOnes(nums []int) int {
	maxOnes := 0
	currMax := 0

	for i := 0; i < len(nums); i++ {
		if nums[i] == 1 {
			currMax++
		}
		if currMax > maxOnes {
			maxOnes = currMax
		}
		if nums[i] != 1  {
			currMax = 0
		}
	}	
	return maxOnes
}
