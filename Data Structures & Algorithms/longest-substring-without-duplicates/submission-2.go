func lengthOfLongestSubstring(s string) int {
	max := 0
	l := 0
	charSet := make(map[byte]bool)


	for r := 0; r < len(s); r++ {
		for charSet[s[r]] {
			delete(charSet, s[l])
			l++
		}
		charSet[s[r]] = true
		if r - l + 1 > max {
			max = r - l + 1
		}
	}

	return max
}
