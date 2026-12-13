package huffman

type HuffMinHeap []*huffTree

func (h HuffMinHeap) Len() int           { return len(h) }
func (h HuffMinHeap) Less(i, j int) bool { return h[i].getWeight() < h[j].getWeight() }
func (h HuffMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *HuffMinHeap) Push(x any) {
	*h = append(*h, x.(*huffTree))
}

func (h *HuffMinHeap) Pop() any {
	old := *h
	n := len(*h)
	x := old[n-1]
	old[n-1] = nil
	*h = old[0 : n-1]
	return x
}
