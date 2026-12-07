// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func insertionSort(pairs []Pair) [][]Pair {
	res := [][]Pair{}

	for i := 0; i < len(pairs); i++ {
		j := i-1
		for j >= 0 && pairs[j+1].Key < pairs[j].Key {
			tmp := pairs[j+1]
			pairs[j+1] = pairs[j]
			pairs[j] = tmp
			j--
		}

		cp := make([]Pair, len(pairs))
		copy(cp, pairs)
		res = append(res, cp)
	}
	
	return res
}
