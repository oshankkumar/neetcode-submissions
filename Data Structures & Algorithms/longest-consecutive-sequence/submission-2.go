func longestConsecutive(nums []int) int {
	uniqNums := make(map[int]struct{})
	for _, n := range nums {
		uniqNums[n] = struct{}{}
	}

	var maxLen int
	for _, n := range nums {
		if _, ok := uniqNums[n-1]; ok {
			continue
		}

		var currLen int
		for start := n; ; start++ {
			if _, ok := uniqNums[start]; !ok {
				break
			}
			currLen++
		}

		maxLen = max(maxLen, currLen)
	}

	return maxLen
}
