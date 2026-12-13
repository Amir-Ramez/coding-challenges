package huffman

import "testing"

func TestBuildHuffTreeEmpty(t *testing.T) {
	var h HuffMinHeap
	if _, err := buildHuffTree(&h); err == nil {
		t.Fatal("expected error for empty heap")
	}
	if _, err := buildHuffTree(nil); err == nil {
		t.Fatal("expected error for nil heap")
	}
}

func TestBuildHuffTreeSingleNode(t *testing.T) {
	h := &HuffMinHeap{newHuffTreeAsLeaf('a', 4)}
	tree, err := buildHuffTree(h)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree.getWeight() != 4 {
		t.Fatalf("got weight %d, want 4", tree.getWeight())
	}
	if !tree.root.isLeaf() {
		t.Fatal("single-node tree should be a leaf")
	}
}

func TestBuildHuffTreeCombinesWeights(t *testing.T) {
	// Weights 1,2,3,4 -> Huffman root weight = 10
	h := &HuffMinHeap{
		newHuffTreeAsLeaf('a', 1),
		newHuffTreeAsLeaf('b', 2),
		newHuffTreeAsLeaf('c', 3),
		newHuffTreeAsLeaf('d', 4),
	}
	tree, err := buildHuffTree(h)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tree.getWeight() != 10 {
		t.Fatalf("root weight: got %d, want 10", tree.getWeight())
	}
	if tree.root.isLeaf() {
		t.Fatal("multi-node tree root should be internal")
	}
	if h.Len() != 1 {
		t.Fatalf("heap should contain exactly 1 tree, has %d", h.Len())
	}
}
