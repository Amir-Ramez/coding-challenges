package huffman

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func TestWriteHeader(t *testing.T) {
	tree := newHuffTreeAsInternal(
		newHuffLeafNode('a', 5),
		newHuffTreeAsInternal(
			newHuffLeafNode('b', 2),
			newHuffLeafNode('c', 1),
		).root,
	)

	const originalSize = 8

	var buf bytes.Buffer

	err := writeHeader(&buf, tree, originalSize)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data := buf.Bytes()

	// Check magic number.
	if got := string(data[:4]); got != magicNumber {
		t.Errorf("expected magic number %q, got %q", magicNumber, got)
	}

	// Check original input size.
	gotOriginalSize := binary.BigEndian.Uint64(data[4:12])
	if gotOriginalSize != originalSize {
		t.Errorf("expected original size %d, got %d",
			originalSize, gotOriginalSize)
	}

	// Check serialized tree length.
	treeLength := binary.BigEndian.Uint32(data[12:16])
	expectedTree := []byte{'0', '1', 'a', '0', '1', 'b', '1', 'c'}

	if int(treeLength) != len(expectedTree) {
		t.Fatalf("expected tree length %d, got %d",
			len(expectedTree), treeLength)
	}

	// Check serialized tree.
	gotTree := data[16 : 16+treeLength]

	if !bytes.Equal(gotTree, expectedTree) {
		t.Errorf("expected serialized tree %q, got %q",
			expectedTree, gotTree)
	}

	// Check total header size.
	expectedSize := 16 + len(expectedTree)

	if len(data) != expectedSize {
		t.Errorf("expected header size %d, got %d",
			expectedSize, len(data))
	}
}

func TestWriteHeaderEmptyInput(t *testing.T) {
	var buf bytes.Buffer

	err := writeHeader(&buf, nil, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data := buf.Bytes()

	if len(data) != 16 {
		t.Fatalf("expected header size 16, got %d", len(data))
	}

	if got := string(data[:4]); got != magicNumber {
		t.Errorf("expected magic number %q, got %q", magicNumber, got)
	}

	if got := binary.BigEndian.Uint64(data[4:12]); got != 0 {
		t.Errorf("expected original size 0, got %d", got)
	}

	if got := binary.BigEndian.Uint32(data[12:16]); got != 0 {
		t.Errorf("expected tree length 0, got %d", got)
	}
}

func TestWriteHeaderInconsistentInput(t *testing.T) {
	tests := []struct {
		name         string
		tree         *huffTree
		originalSize uint64
	}{
		{
			name:         "nil tree with non-empty input",
			tree:         nil,
			originalSize: 1,
		},
		{
			name:         "empty tree with non-empty input",
			tree:         &huffTree{},
			originalSize: 1,
		},
		{
			name:         "non-empty tree with zero input",
			tree:         newHuffTreeAsLeaf('a', 1),
			originalSize: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			err := writeHeader(&buf, tt.tree, tt.originalSize)
			if err == nil {
				t.Fatal("expected error for inconsistent input")
			}

			if buf.Len() != 0 {
				t.Errorf("expected no bytes written, got %d", buf.Len())
			}
		})
	}
}

type failingWriter struct{}

func (f failingWriter) Write(p []byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestWriteHeaderWriterError(t *testing.T) {
	tree := newHuffTreeAsLeaf('a', 1)

	err := writeHeader(failingWriter{}, tree, 1)
	if err == nil {
		t.Fatal("expected writer error")
	}

	if err.Error() != "write failed" {
		t.Errorf("expected writer error, got %v", err)
	}
}

type zeroWriter struct{}

func (z zeroWriter) Write(p []byte) (int, error) {
	return 0, nil
}

func TestWriteHeaderShortWrite(t *testing.T) {
	tree := newHuffTreeAsLeaf('a', 1)

	err := writeHeader(zeroWriter{}, tree, 1)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("expected io.ErrShortWrite, got %v", err)
	}
}
