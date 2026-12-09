package leetcode

import "slices"

func productExceptSelf(nums []int) []int {
	products := make([]int, len(nums))
	prefix := 1
	for i, n := range nums {
		products[i] = prefix
		prefix *= n
	}
	suffix := 1
	for i, n := range slices.Backward(nums) {
		products[i] *= suffix
		suffix *= n
	}
	return products
}
