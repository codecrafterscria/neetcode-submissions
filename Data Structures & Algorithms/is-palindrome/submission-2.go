func isPalindrome(s string) bool {
	if len(s) == 0 || len(s) == 1 {
		return true
	}
	r := []rune{}
	for _, c := range s {
		if isAlphaNum(c) {
			r = append(r, toLower(c))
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

func isAlphaNum(c rune) bool {
	if (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
		return true
	}
	return false
}

func toLower(c rune) rune {
	if (c >= 'A' && c <= 'Z') {
		offset := 'a' - 'A'
		return c + offset
	}
	return c
}
