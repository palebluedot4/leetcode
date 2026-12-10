class Solution:
    def isValidSudoku(self, board: list[list[str]]) -> bool:
        seen: set[tuple[str, int, str]] = set()
        for i, row in enumerate(board):
            for j, cell in enumerate(row):
                if cell == ".":
                    continue
                keys = {
                    ("row", i, cell),
                    ("col", j, cell),
                    ("box", i // 3 * 3 + j // 3, cell),
                }
                if not seen.isdisjoint(keys):
                    return False
                seen |= keys
        return True
