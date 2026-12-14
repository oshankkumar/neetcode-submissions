
func twoSum(numbers []int, target int) []int {
	left, right := 0, len(numbers)-1

	for left < right {
		switch {
		case numbers[left]+numbers[right] == target:
			return []int{left + 1, right + 1}
		case numbers[left]+numbers[right] < target:
			left++
		case numbers[left]+numbers[right] > target:
			right--
		}
	}

	return nil
}
