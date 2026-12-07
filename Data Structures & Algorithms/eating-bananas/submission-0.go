import "slices"
func minEatingSpeed(piles []int, h int) int {
	slices.Sort(piles)
	maxK := piles[len(piles) - 1]

	low := 1
	high := maxK

	res := high

	for low <= high {
		k := low + (high - low) / 2

		hours := 0
		for _, bananas := range piles {
			hours += int(math.Ceil(float64(bananas) / float64(k)))
		}

		if hours <= h {
			res = min(res, k)
			high = k - 1
		} else if hours > h {
			low = k + 1
		}
	}
	return res
}

func min(a, b int) int {
	if a > b {
		return b
	}
	return a
}
