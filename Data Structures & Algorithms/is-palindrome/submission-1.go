func isPalindrome(s string) bool {
	if len(s) == 0 || len(s) == 1 {
		return true
	}
	r := []rune{}
	for _, c := range s {
		if unicode.IsNumber(c) || unicode.IsLetter(c) {
			r = append(r, unicode.ToLower(c))
		}
	}

	i := 0
	j := len(r) - 1
	for i < j {
		if r[i] != r[j] {
			return false
		}
		i++
		j--
	}
	return true
}
