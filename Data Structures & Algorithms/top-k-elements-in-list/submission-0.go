func topKFrequent(nums []int, k int) []int {
	freqs := map[int]int{}

	for _, num := range nums {
		if _, ok := freqs[num]; !ok {
			freqs[num] = 0
		}
		freqs[num]++
	}
	

	freqNums := make([][]int, len(nums) + 1)

	for num, freq := range freqs {
		if len(freqNums[freq]) == 0 {
			freqNums[freq] = []int{}
		}
		freqNums[freq] = append(freqNums[freq], num)
	}

	topNums := make([]int, k)
	i := 0
	for j := len(freqNums) - 1; i < k; j-- {
		for _, num := range freqNums[j] {
			topNums[i] = num
			i++
		}
	}
	return topNums
}
