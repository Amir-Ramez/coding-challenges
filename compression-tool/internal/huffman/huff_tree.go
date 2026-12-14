package huffman

import (
	"container/heap"
	"errors"
)

type node interface {
	isLeaf() bool
	getWeight() int
}

type leafNode struct {
	char   byte
	weight int
}

func newHuffLeafNode(char byte, weight int) *leafNode {
	return &leafNode{
		char:   char,
		weight: weight,
	}
}

func (h leafNode) isLeaf() bool {
	return true
}

func (h leafNode) getWeight() int {
	return h.weight
}

type internalNode struct {
	weight int
	left   node
	right  node
}

func newHuffInternalNode(left, right node) *internalNode {
	return &internalNode{
		left:   left,
		right:  right,
		weight: left.getWeight() + right.getWeight(),
	}
}

func (h internalNode) isLeaf() bool {
	return false
}

func (h internalNode) getWeight() int {
	return h.weight
}

type huffTree struct {
	root node
}

func newHuffTreeAsLeaf(char byte, weight int) *huffTree {
	return &huffTree{
		root: newHuffLeafNode(char, weight),
	}
}

func newHuffTreeAsInternal(left, right node) *huffTree {
	return &huffTree{
		root: newHuffInternalNode(left, right),
	}
}

func (h huffTree) getWeight() int {
	return h.root.getWeight()
}

func buildHuffTree(hh *HuffMinHeap) (*huffTree, error) {
	if hh == nil || len(*hh) == 0 {
		return nil, errors.New("cannot build Huffman tree from empty heap")
	}

	heap.Init(hh)

	for len(*hh) > 1 {
		left := heap.Pop(hh).(*huffTree)
		right := heap.Pop(hh).(*huffTree)

		parent := newHuffTreeAsInternal(left.root, right.root)

		heap.Push(hh, parent)
	}

	return (*hh)[0], nil
}

func (h *huffTree) codes() map[byte]string {
	codes := make(map[byte]string)

	var buildCodes func(root node, prefix string)
	buildCodes = func(root node, prefix string) {
		if root == nil {
			return
		}

		if root.isLeaf() {
			leaf := root.(*leafNode)

			if prefix == "" {
				prefix = "0"
			}

			codes[leaf.char] = prefix
			return
		}

		internal := root.(*internalNode)

		buildCodes(internal.left, prefix+"0")
		buildCodes(internal.right, prefix+"1")
	}

	buildCodes(h.root, "")

	return codes
}
