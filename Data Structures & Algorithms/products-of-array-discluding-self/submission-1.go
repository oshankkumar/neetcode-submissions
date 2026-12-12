
func productExceptSelf(nums []int) []int {
	result := make([]int, len(nums))

	nonZeroProduct := 1
	var zeroCount, zeroAt int
	for i, num := range nums {
		if num == 0 {
			zeroCount++
			zeroAt = i
			continue
		}
		nonZeroProduct *= num
	}

	if zeroCount > 1 {
		return result
	}

	if zeroCount == 1 {
		result[zeroAt] = nonZeroProduct
		return result
	}

	for i, num := range nums {
		result[i] = nonZeroProduct / num
	}

	return result
}
