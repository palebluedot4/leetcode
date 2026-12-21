package leetcode

import "unicode"

func isPalindrome(s string) bool {
	i, j := 0, len(s)-1
	for i < j {
		a, b := rune(s[i]), rune(s[j])
		switch {
		case !unicode.IsLetter(a) && !unicode.IsDigit(a):
			i++
		case !unicode.IsLetter(b) && !unicode.IsDigit(b):
			j--
		case unicode.ToLower(a) != unicode.ToLower(b):
			return false
		default:
			i++
			j--
		}
	}
	return true
}
