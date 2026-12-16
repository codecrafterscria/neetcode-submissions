func searchMatrix(matrix [][]int, target int) bool {
	rows := len(matrix)
	cols := len(matrix[0])

	l := 0
	r := cols * rows - 1

	for l <= r {
		m := l + (r - l) / 2


		col := m % cols
		row := m / cols

		if matrix[row][col] > target {
			r = m - 1
		} else if matrix[row][col] < target {
			l = m + 1
		} else {
			return true
		}
	}

	return false

}
