package ds

type FreqItem struct {
	Freq int
	Item any
}

type FreqHeap struct {
	Arr []FreqItem
	Min bool
}

func (h FreqHeap) Len() int { return len(h.Arr) }
func (h FreqHeap) Less(i, j int) bool {
	if h.Min {
		return h.Arr[i].Freq < h.Arr[j].Freq
	}
	return h.Arr[i].Freq > h.Arr[j].Freq
}
func (h FreqHeap) Swap(i, j int) { h.Arr[i], h.Arr[j] = h.Arr[j], h.Arr[i] }

func (h *FreqHeap) Push(x any) {
	h.Arr = append(h.Arr, x.(FreqItem))
}

func (h *FreqHeap) Pop() any {
	old := h.Arr
	n := len(old)
	x := old[n-1]
	h.Arr = old[0 : n-1]
	return x
}
