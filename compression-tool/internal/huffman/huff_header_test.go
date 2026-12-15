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

	var buf bytes.Buffer

	err := writeHeader(&buf, tree)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data := buf.Bytes()

	if got := string(data[:4]); got != magicNumber {
		t.Errorf("expected magic number %q, got %q", magicNumber, got)
	}

	treeLength := binary.BigEndian.Uint32(data[4:8])
	expectedTree := []byte{'0', '1', 'a', '0', '1', 'b', '1', 'c'}

	if int(treeLength) != len(expectedTree) {
		t.Fatalf("expected tree length %d, got %d",
			len(expectedTree), treeLength)
	}

	gotTree := data[8 : 8+treeLength]

	if !bytes.Equal(gotTree, expectedTree) {
		t.Errorf("expected serialized tree %q, got %q",
			expectedTree, gotTree)
	}

	expectedSize := 8 + len(expectedTree)

	if len(data) != expectedSize {
		t.Errorf("expected header size %d, got %d",
			expectedSize, len(data))
	}
}

func TestWriteHeaderNilTree(t *testing.T) {
	var buf bytes.Buffer

	err := writeHeader(&buf, nil)
	if err == nil {
		t.Fatal("expected error for nil tree")
	}

	if buf.Len() != 0 {
		t.Errorf("expected no bytes written, got %d", buf.Len())
	}
}

func TestWriteHeaderEmptyTree(t *testing.T) {
	var buf bytes.Buffer
	tree := &huffTree{}

	err := writeHeader(&buf, tree)
	if err == nil {
		t.Fatal("expected error for empty tree")
	}

	if buf.Len() != 0 {
		t.Errorf("expected no bytes written, got %d", buf.Len())
	}
}

type failingWriter struct{}

func (f failingWriter) Write(p []byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestWriteHeaderWriterError(t *testing.T) {
	tree := newHuffTreeAsLeaf('a', 1)

	err := writeHeader(failingWriter{}, tree)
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

	err := writeHeader(zeroWriter{}, tree)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("expected io.ErrShortWrite, got %v", err)
	}
}
