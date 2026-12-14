
func isAlphaNumeric(b byte) bool {
	return ('0' <= b && b <= '9') || ('a' <= b && b <= 'z')
}

func isPalindrome(s string) bool {
	s = strings.ToLower(s)

	var left int
	b := []byte(s)
	for right := 0; right < len(b); right++ {
		if isAlphaNumeric(b[right]) {
			b[left] = b[right]
			left++
		}
	}

	s = string(b[:left])

	left, right := 0, len(s)-1
	for left < right {
		if s[left] != s[right] {
			return false
		}
		left++
		right--
	}

	return true
}
