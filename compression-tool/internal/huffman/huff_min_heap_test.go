package huffman

import (
	"container/heap"
	"testing"
)

func TestHuffMinHeapOrdersByWeight(t *testing.T) {
	h := &HuffMinHeap{
		newHuffTreeAsLeaf('a', 5),
		newHuffTreeAsLeaf('b', 1),
		newHuffTreeAsLeaf('c', 3),
	}
	heap.Init(h)

	want := []int{1, 3, 5}
	for i, w := range want {
		got := heap.Pop(h).(*huffTree).getWeight()
		if got != w {
			t.Fatalf("pop %d: got weight %d, want %d", i, got, w)
		}
	}
	if h.Len() != 0 {
		t.Fatalf("heap should be empty, has %d", h.Len())
	}
}

func TestHuffMinHeapPushPop(t *testing.T) {
	h := &HuffMinHeap{}
	heap.Init(h)

	heap.Push(h, newHuffTreeAsLeaf('x', 10))
	heap.Push(h, newHuffTreeAsLeaf('y', 2))
	heap.Push(h, newHuffTreeAsLeaf('z', 7))

	if got := heap.Pop(h).(*huffTree).getWeight(); got != 2 {
		t.Fatalf("first pop: got %d, want 2", got)
	}
	if h.Len() != 2 {
		t.Fatalf("len after pop: got %d, want 2", h.Len())
	}
}
