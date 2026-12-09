package leetcode

func productExceptSelf(nums []int) []int {
	products := make([]int, len(nums))
	prefix := 1
	for i, n := range nums {
		products[i] = prefix
		prefix *= n
	}
	suffix := 1
	for i := len(nums) - 1; i >= 0; i-- {
		products[i] *= suffix
		suffix *= nums[i]
	}
	return products
}
