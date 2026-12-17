package huffman

import (
	"bytes"
	"container/heap"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const magicNumber = "HUF1"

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

func (h leafNode) getChar() byte {
	return h.char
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

func countFrequencies(r io.Reader) (map[byte]int, error) {
	freq := make(map[byte]int)
	buf := make([]byte, 32*1024)

	for {
		n, err := r.Read(buf)

		for i := range n {
			freq[buf[i]]++
		}

		if err != nil {
			if err == io.EOF {
				return freq, nil
			}

			return nil, err
		}
	}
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

func (h *huffTree) serialize() []byte {
	if h == nil || h.root == nil {
		return nil
	}

	var buf []byte

	var serializeNode func(root node)
	serializeNode = func(root node) {
		if root == nil {
			return
		}

		if root.isLeaf() {
			buf = append(buf, '1', root.(*leafNode).getChar())
			return
		}

		buf = append(buf, '0')

		internal := root.(*internalNode)
		serializeNode(internal.left)
		serializeNode(internal.right)
	}

	serializeNode(h.root)

	return buf
}

// writeHeader writes the Huffman file header to w.
//
// The header consists of:
//   - 4 bytes: magic number identifying the file format.
//   - 8 bytes: original input size, encoded as a big-endian uint64.
//   - 4 bytes: serialized tree length, encoded as a big-endian uint32.
//   - N bytes: serialized Huffman tree.
//
// The original input size allows the decoder to determine when to stop
// decoding, even when the final payload byte contains padding bits.
//
// The compressed payload is written after the header.
func writeHeader(w io.Writer, tree *huffTree, originalSize uint64) error {
	if w == nil {
		return errors.New("nil writer")
	}

	emptyTree := tree == nil || tree.root == nil

	if (originalSize == 0) != emptyTree {
		return errors.New("original size and Huffman tree are inconsistent")
	}

	var serializedTree []byte

	if !emptyTree {
		serializedTree = tree.serialize()
	}

	if uint64(len(serializedTree)) > uint64(^uint32(0)) {
		return errors.New("serialized Huffman tree is too large")
	}

	if err := writeAll(w, []byte(magicNumber)); err != nil {
		return err
	}

	var originalSizeBytes [8]byte
	binary.BigEndian.PutUint64(originalSizeBytes[:], originalSize)

	if err := writeAll(w, originalSizeBytes[:]); err != nil {
		return err
	}

	var treeLengthBytes [4]byte
	binary.BigEndian.PutUint32(treeLengthBytes[:], uint32(len(serializedTree)))

	if err := writeAll(w, treeLengthBytes[:]); err != nil {
		return err
	}

	return writeAll(w, serializedTree)
}

// writeAll writes the entire data slice to w.
//
// Unlike a single call to Write, it handles writers that write only
// part of the supplied data.
func writeAll(w io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := w.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}

	return nil
}

func Encode(src io.Reader, dst io.Writer) error {
	if src == nil {
		return errors.New("nil reader")
	}
	if dst == nil {
		return errors.New("nil writer")
	}

	data, err := io.ReadAll(src)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	frequencies, err := countFrequencies(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("count frequencies: %w", err)
	}

	if len(data) == 0 {
		return writeHeader(dst, nil, 0)
	}

	var hh HuffMinHeap
	for b, frequency := range frequencies {
		hh = append(hh, newHuffTreeAsLeaf(b, frequency))
	}

	tree, err := buildHuffTree(&hh)
	if err != nil {
		return fmt.Errorf("build Huffman tree: %w", err)
	}

	codes := tree.codes()

	if err := writeHeader(dst, tree, uint64(len(data))); err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	bw := newBitWriter(dst)

	for _, b := range data {
		code, ok := codes[b]
		if !ok {
			return fmt.Errorf("missing Huffman code for byte %d", b)
		}

		for _, bit := range code {
			if err := bw.writeBit(bit == '1'); err != nil {
				return fmt.Errorf("write encoded bit: %w", err)
			}
		}
	}

	if err := bw.flush(); err != nil {
		return fmt.Errorf("flush encoded bits: %w", err)
	}

	return nil
}
