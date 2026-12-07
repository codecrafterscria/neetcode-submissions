func calPoints(operations []string) int {
	record := []int{}
	head := 0

	for i := 0; i < len(operations); i++ {
		if operations[i] == "+" {
			if head > 1 {
				record = append(record, record[head-1] + record[head-2])
				head++
			}
		} else if operations[i] == "D" {
			if head > 0 {
				record = append(record, record[head-1] * 2)
				head++
			}
		} else if operations[i] == "C" {
			head--
			record = record[:head]
		} else {
			num, _ := strconv.Atoi(operations[i])	
			record = append(record, num)
			head++
		}
	}
	total := 0
	for i := 0; i < len(record); i++ {
		total += record[i]
	}
	return total
}
