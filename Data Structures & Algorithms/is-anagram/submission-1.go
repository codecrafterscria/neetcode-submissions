import "slices"

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sr := []rune(s)
	st := []rune(t)

	slices.Sort(sr)
	slices.Sort(st)

	if string(sr) == string(st) {
		return true
	}
	return false
}
