func search(nums []int, target int) int {
	l := 0
	r := len(nums) - 1

	for l < r {
		m := l + (r - l) / 2

		if nums[r] < nums[m] {
			l = m + 1	
		} else {
			r = m
		}
	}

	if l >= 1 {
		if res := bSearch(nums, 0, l - 1, target); res != -1 {
			return res
		}
	}
	if res := bSearch(nums, l, len(nums) - 1, target); res != -1 {
		return res
	}
	return -1
}

func bSearch(nums []int, l, r, target int) int {
	if r == 0 {
		if nums[0] == target {
			return 0
		}
		return -1
	}
	for l <= r {
		m := l + (r - l) / 2

		if nums[m] > target {
			r = m - 1
		} else if nums[m] < target {
			l = m + 1
		} else {
			return m
		}
	}

	return -1
}
