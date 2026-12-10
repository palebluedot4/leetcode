class Solution:
    def isValidSudoku(self, board: list[list[str]]) -> bool:
        seen: set[tuple[str, int, str]] = set()
        for i, row in enumerate(board):
            for j, c in enumerate(row):
                if c == ".":
                    continue
                keys = {("row", i, c), ("col", j, c), ("box", i // 3 * 3 + j // 3, c)}
                if not seen.isdisjoint(keys):
                    return False
                seen |= keys
        return True
