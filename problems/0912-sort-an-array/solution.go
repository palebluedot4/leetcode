package leetcode

import (
	"math/bits"
	"math/rand/v2"
)

func sortArray(nums []int) []int {
	heapSort(nums)
	return nums
}

func heapSort(h []int) {
	for i := len(h)/2 - 1; i >= 0; i-- {
		siftDown(h, i)
	}
	for end := len(h) - 1; end > 0; end-- {
		h[0], h[end] = h[end], h[0]
		siftDown(h[:end], 0)
	}
}

func siftDown(h []int, i int) {
	for {
		c := 2*i + 1
		if c >= len(h) {
			return
		}
		if c+1 < len(h) && h[c+1] > h[c] {
			c++
		}
		if h[i] >= h[c] {
			return
		}
		h[i], h[c] = h[c], h[i]
		i = c
	}
}

func sortArrayIntrosort(nums []int) []int {
	quickSort(nums, 2*bits.Len(uint(len(nums))))
	return nums
}

func quickSort(s []int, limit int) {
	const maxInsertion = 12
	for len(s) > maxInsertion {
		if limit == 0 {
			heapSort(s)
			return
		}
		limit--
		p := partition(s)
		if left, right := s[:p+1], s[p+1:]; len(left) < len(right) {
			quickSort(left, limit)
			s = right
		} else {
			quickSort(right, limit)
			s = left
		}
	}
	insertionSort(s)
}

func partition(s []int) int {
	r := rand.IntN(len(s))
	s[0], s[r] = s[r], s[0]
	pivot := s[0]
	i, j := -1, len(s)
	for {
		i++
		for s[i] < pivot {
			i++
		}
		j--
		for s[j] > pivot {
			j--
		}
		if i >= j {
			return j
		}
		s[i], s[j] = s[j], s[i]
	}
}

func insertionSort(s []int) {
	for i := 1; i < len(s); i++ {
		key, j := s[i], i
		for ; j > 0 && s[j-1] > key; j-- {
			s[j] = s[j-1]
		}
		s[j] = key
	}
}
