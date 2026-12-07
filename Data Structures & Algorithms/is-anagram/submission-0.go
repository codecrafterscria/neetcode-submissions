func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	charsS := map[string]int{}
	charsT := map[string]int{}

	for i:= 0; i < len(s); i++{
		sc := string(s[i])
		tc := string(t[i])
		if _, ok := charsS[sc]; !ok {
			charsS[sc] = 0
		}
		if _, ok := charsT[tc]; !ok {
			charsT[tc] = 0
		}
		charsS[sc]++
		charsT[tc]++
	}

	for charS, occS := range charsS {
		occT, ok := charsT[charS]
		if !ok {
			return false
		}
		if occT != occS {
			return false
		}
	}
	return true
}
