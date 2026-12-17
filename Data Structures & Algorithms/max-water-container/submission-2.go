func maxArea(heights []int) int {
	var mArea int

	left, right := 0, len(heights)-1

	for left < right {
		mArea = max(mArea, (right-left)*min(heights[left], heights[right]))
		if heights[left] < heights[right] {
			left++
		} else {
			right--
		}
	}

	return mArea
}
