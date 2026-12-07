func productExceptSelf(nums []int) []int {
	prefix := make([]int, len(nums))
	postfix := make([]int, len(nums))

	prefix[0] = nums[0]
	for i := 1; i < len(nums); i++ {
		prefix[i] = nums[i] * prefix[i-1]
	}

	postfix[len(nums) - 1] = nums[len(nums) - 1]
	for i := len(nums) - 2; i >= 0; i-- {
		postfix[i] = nums[i] * postfix[i+1]
	}

	res := make([]int, len(nums))
	for i := 0; i < len(nums); i++ {
		pre := 1
		post := 1
		if i != 0 {
			pre = prefix[i-1]
		}
		if i != len(nums) - 1 {
			post = postfix[i+1]
		}
		res[i] = pre * post
	}
	return res
}
