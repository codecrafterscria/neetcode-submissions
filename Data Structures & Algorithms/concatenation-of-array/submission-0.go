func getConcatenation(nums []int) []int {
	ans := make([]int, len(nums) * 2)

	nl := len(nums)
	for i := 0; i < len(nums); i++ {
		ans[i] = nums[i]
		ans[i + nl] = nums[i]
	}
	return ans
}
