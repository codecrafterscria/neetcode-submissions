// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func mergeSort(pairs []Pair) []Pair {
	s := 0
	e := len(pairs) - 1

	return mergeSortHelper(pairs, s, e)
}

func mergeSortHelper(pairs []Pair, s, e int) []Pair {
	if e - s + 1 <= 1 {
		return pairs
	}

	m := s + (e - s) / 2

	mergeSortHelper(pairs, s, m)
	mergeSortHelper(pairs, m+1, e)

	merge(pairs, s, m, e)

	return pairs
}

func merge(pairs []Pair, s, m, e int) {
	l := make([]Pair, m-s+1)
	r := make([]Pair, e-m)
	copy(l, pairs[s:m+1])
	copy(r, pairs[m+1:e+1])

	i := 0 // index for l
	j := 0 // index for r
	k := s // index for pairs

	for i < len(l) && j < len(r) {
		if l[i].Key <= r[j].Key {
			pairs[k] = l[i]
			i++
		} else {
			pairs[k] = r[j]
			j++
		}
		k++
	}

	for i < len(l) {
		pairs[k] = l[i]
		i++
		k++
	}

	for j < len(r) {
		pairs[k] = r[j]
		j++
		k++
	}
}