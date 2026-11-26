class Solution:
    def sortArray(self, nums: list[int]) -> list[int]:
        def sift_down(root: int, size: int) -> None:
            while (child := 2 * root + 1) < size:
                if child + 1 < size and nums[child + 1] > nums[child]:
                    child += 1
                if nums[root] >= nums[child]:
                    return
                nums[root], nums[child] = nums[child], nums[root]
                root = child

        n = len(nums)
        for i in reversed(range(n // 2)):
            sift_down(i, n)
        for end in reversed(range(1, n)):
            nums[0], nums[end] = nums[end], nums[0]
            sift_down(0, end)
        return nums
