// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func insertionSort(pairs []Pair) [][]Pair {
	res := [][]Pair{}

	for i := 0; i < len(pairs); i++ {
		j := i - 1
		for j >= 0 && pairs[j].Key > pairs[j + 1].Key {
			pairs[j], pairs[j + 1] = pairs[j + 1], pairs[j]
			j--
		}
		r := make([]Pair, len(pairs))
		copy(r, pairs)
		res = append(res, r)
	}

	return res
}
