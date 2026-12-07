func searchMatrix(matrix [][]int, target int) bool {
	rows := len(matrix)
	cols := len(matrix[0])
	
	l := 0
	h := rows * cols - 1

	for l <= h {
		m := l + (h - l) / 2

		c := m % cols
		r := m / cols

		if matrix[r][c] > target {
			h = m - 1
		} else if matrix[r][c] < target {
			l = m + 1
		} else {
			return true
		}
	}

	return false
}
