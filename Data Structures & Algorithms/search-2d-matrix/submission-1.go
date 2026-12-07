func searchMatrix(matrix [][]int, target int) bool {
	if len(matrix) == 0 {
		return false
	}
	rows := len(matrix)
	cols := len(matrix[0])

	low := 0
	high := rows * cols - 1

	for low <= high {
		mid := low + (high - low) / 2

		row := mid / cols
		col := mid % cols

		if matrix[row][col] < target {
			low = mid + 1
		} else if matrix[row][col] > target {
			high = mid - 1
		} else {
			return true
		}
	}
	return false
}
