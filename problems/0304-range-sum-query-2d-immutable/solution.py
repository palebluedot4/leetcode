from itertools import accumulate


class NumMatrix:
    def __init__(self, matrix: list[list[int]]) -> None:
        sums = [[0] * (len(matrix[0]) + 1)]
        for row in matrix:
            prefix = [0, *accumulate(row)]
            sums.append([a + b for a, b in zip(sums[-1], prefix, strict=True)])
        self._sums = sums

    def sumRegion(self, row1: int, col1: int, row2: int, col2: int) -> int:
        sums = self._sums
        return (
            sums[row2 + 1][col2 + 1]
            - sums[row1][col2 + 1]
            - sums[row2 + 1][col1]
            + sums[row1][col1]
        )
