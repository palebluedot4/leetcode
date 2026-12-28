package leetcode

func twoSum(numbers []int, target int) []int {
	i, j := 0, len(numbers)-1
	for i < j {
		sum := numbers[i] + numbers[j]
		switch {
		case sum < target:
			i++
		case sum > target:
			j--
		default:
			return []int{i + 1, j + 1}
		}
	}
	return nil
}
