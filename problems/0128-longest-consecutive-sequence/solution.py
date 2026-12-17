class Solution:
    def longestConsecutive(self, nums: list[int]) -> int:
        present = set(nums)
        longest = 0
        for num in present:
            if num - 1 in present:
                continue
            length = 1
            while num + length in present:
                length += 1
            longest = max(longest, length)
        return longest
