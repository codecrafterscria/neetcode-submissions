// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func insertionSort(pairs []Pair) [][]Pair {
	res := make([][]Pair, len(pairs))

	for i := 1; i <= len(pairs); i++ {
		ps := make([]Pair, len(pairs))
		copy(ps, pairs)
		res[i-1] = ps
		if i == len(pairs) {
			continue
		}

		j := i - 1
		for j >= 0 && pairs[j+1].Key < pairs[j].Key {
			tmp := pairs[j+1]
			pairs[j+1] = pairs[j]
			pairs[j] = tmp
			j -= 1
		}

	}

	return res
}