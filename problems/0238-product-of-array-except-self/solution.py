class Solution:
    def productExceptSelf(self, nums: list[int]) -> list[int]:
        products = [1] * len(nums)
        prefix = 1
        for i, num in enumerate(nums):
            products[i] = prefix
            prefix *= num
        suffix = 1
        for i in reversed(range(len(nums))):
            products[i] *= suffix
            suffix *= nums[i]
        return products
