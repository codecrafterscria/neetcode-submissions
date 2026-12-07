func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sFreqs := make(map[rune]int, len(s))
	tFreqs := make(map[rune]int, len(t))

	sRunes := []rune(s)
	tRunes := []rune(t)

	for i := 0; i < len(s); i++ {
		sChar := sRunes[i]	
		tChar := tRunes[i]	

		if _, ok := sFreqs[sChar]; !ok {
			sFreqs[sChar] = 0
		}

		if _, ok := tFreqs[tChar]; !ok {
			tFreqs[tChar] = 0
		}

		sFreqs[sChar]++
		tFreqs[tChar]++
	}

	for c, sFreq := range sFreqs {
		 tFreq, ok := tFreqs[c]
		 if !ok {
			return false
		}
		if tFreq != sFreq {
			return false
		}
	}
	return true
}
