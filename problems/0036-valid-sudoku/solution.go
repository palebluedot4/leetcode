package leetcode

func isValidSudoku(board [][]byte) bool {
	var rows, cols, boxes [9][9]bool
	for i, row := range board {
		for j, c := range row {
			if c == '.' {
				continue
			}
			d := c - '1'
			b := i/3*3 + j/3
			if rows[i][d] || cols[j][d] || boxes[b][d] {
				return false
			}
			rows[i][d], cols[j][d], boxes[b][d] = true, true, true
		}
	}
	return true
}
