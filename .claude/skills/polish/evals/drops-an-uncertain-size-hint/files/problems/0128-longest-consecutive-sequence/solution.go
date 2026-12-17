package leetcode

func longestConsecutive(nums []int) int {
	present := make(map[int]bool, len(nums))
	for _, n := range nums {
		present[n] = true
	}
	longest := 0
	for n := range present {
		if present[n-1] {
			continue
		}
		length := 1
		for present[n+length] {
			length++
		}
		longest = max(longest, length)
	}
	return longest
}
