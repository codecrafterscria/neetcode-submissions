import "slices"

func groupAnagrams(strs []string) [][]string {
	anagrams := map[string][]string{}

	for _, str := range strs {
		r := []rune(str)
		slices.Sort(r)
		s := string(r)
		anagrams[s] = append(anagrams[s], str)
	}
	res := [][]string{}
	for _, v := range anagrams {
		res = append(res, v)
	}
	return res
}
