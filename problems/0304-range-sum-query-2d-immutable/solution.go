package leetcode

type NumMatrix struct {
	sums [][]int
}

func Constructor(matrix [][]int) NumMatrix {
	sums := make([][]int, len(matrix)+1)
	sums[0] = make([]int, len(matrix[0])+1)
	for i, row := range matrix {
		sums[i+1] = make([]int, len(row)+1)
		for j, v := range row {
			sums[i+1][j+1] = sums[i][j+1] + sums[i+1][j] - sums[i][j] + v
		}
	}
	return NumMatrix{sums: sums}
}

func (m *NumMatrix) SumRegion(row1 int, col1 int, row2 int, col2 int) int {
	s := m.sums
	return s[row2+1][col2+1] - s[row1][col2+1] - s[row2+1][col1] + s[row1][col1]
}
