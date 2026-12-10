
type heapItem struct {
	num      int
	priority int
}

type minHeap []heapItem

// Len implements [heap.Interface].
func (m minHeap) Len() int {
	return len(m)
}

// Less implements [heap.Interface].
func (m minHeap) Less(i int, j int) bool {
	return m[i].priority < m[j].priority
}

// Pop implements [heap.Interface].
func (m *minHeap) Pop() any {
	old := *m
	n := len(old)
	item := old[n-1]
	*m = old[:n-1]
	return item
}

// Push implements [heap.Interface].
func (m *minHeap) Push(x any) {
	*m = append(*m, x.(heapItem))
}

// Swap implements [heap.Interface].
func (m minHeap) Swap(i int, j int) {
	m[i], m[j] = m[j], m[i]
}

var _ heap.Interface = (*minHeap)(nil)

func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int)
	for _, n := range nums {
		freq[n]++
	}

	var h minHeap
	for num, count := range freq {
		heap.Push(&h, heapItem{num: num, priority: count})
		if h.Len() > k {
			heap.Pop(&h)
		}
	}

	var result []int
	for _, item := range h {
		result = append(result, item.num)
	}
	return result
}
