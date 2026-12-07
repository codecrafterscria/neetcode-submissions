func threeSum(nums []int) [][]int {
	sort.Ints(nums)

	res := [][]int{} // [] | [-3, 1, 2]

	// test case: [-3, -3, 1, 2, 3, 4]
	for i := 0; i < len(nums); i++ { // i = 0 | 1 | 2
		if nums[i] > 0 {
			break
		}
		if i > 0 && nums[i] == nums[i-1] { // false | true && true | true && false
			continue
		}

		left := i + 1 // 3 | 3 | 3
		right := len(nums) - 1 // 5 | 4 | 3
		for left < right { // true | true | false
			sum := nums[i] + nums[left] + nums[right]
			// a+b+c = 5 | 4
			if sum > 0 { // true | true
				right--
			} else if sum < 0 { // false | false
				left++
			} else { // false | false
				res = append(res, []int{nums[i], nums[left], nums[right]})

				left++
				right--
				for  left < right && nums[left] == nums[left-1]{
					left++
				}
			}
		}
	}
	return res
}
