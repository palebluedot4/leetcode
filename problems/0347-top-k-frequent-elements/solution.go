package leetcode

func topKFrequent(nums []int, k int) []int {
	count := make(map[int]int)
	for _, n := range nums {
		count[n]++
	}
	buckets := make([][]int, len(nums)+1)
	for n, c := range count {
		buckets[c] = append(buckets[c], n)
	}
	top := make([]int, 0, k)
	for c := len(nums); len(top) < k; c-- {
		top = append(top, buckets[c]...)
	}
	return top
}
