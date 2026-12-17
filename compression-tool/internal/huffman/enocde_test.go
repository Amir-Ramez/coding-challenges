package huffman

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func TestEncodeEmptyInput(t *testing.T) {
	var dst bytes.Buffer

	err := Encode(bytes.NewReader(nil), &dst)
	if err != nil {
		t.Fatalf("Encode returned error: %v", err)
	}

	data := dst.Bytes()

	if len(data) != 16 {
		t.Fatalf("expected 16-byte header, got %d bytes", len(data))
	}

	if string(data[:4]) != magicNumber {
		t.Fatalf("unexpected magic number: %q", data[:4])
	}

	if binary.BigEndian.Uint64(data[4:12]) != 0 {
		t.Fatal("expected original size to be 0")
	}

	if binary.BigEndian.Uint32(data[12:16]) != 0 {
		t.Fatal("expected tree length to be 0")
	}
}

func TestEncodeSingleByte(t *testing.T) {
	input := []byte("aaaaa")

	var dst bytes.Buffer

	err := Encode(bytes.NewReader(input), &dst)
	if err != nil {
		t.Fatalf("Encode returned error: %v", err)
	}

	data := dst.Bytes()

	if string(data[:4]) != magicNumber {
		t.Fatalf("unexpected magic number: %q", data[:4])
	}

	originalSize := binary.BigEndian.Uint64(data[4:12])
	if originalSize != uint64(len(input)) {
		t.Fatalf("expected original size %d, got %d", len(input), originalSize)
	}

	treeLength := binary.BigEndian.Uint32(data[12:16])
	if treeLength != 2 {
		t.Fatalf("expected tree length 2, got %d", treeLength)
	}

	// A single-symbol tree: leaf marker followed by 'a'.
	expectedTree := []byte{'1', 'a'}
	if !bytes.Equal(data[16:18], expectedTree) {
		t.Fatalf("unexpected serialized tree: %v", data[16:18])
	}

	// Five zero bits, padded with three zero bits.
	expectedPayload := []byte{0}
	if !bytes.Equal(data[18:], expectedPayload) {
		t.Fatalf("unexpected payload: %08b", data[18:])
	}
}

func TestEncodeMultipleBytes(t *testing.T) {
	input := []byte("hello huffman!")

	var dst bytes.Buffer

	err := Encode(bytes.NewReader(input), &dst)
	if err != nil {
		t.Fatalf("Encode returned error: %v", err)
	}

	data := dst.Bytes()

	if len(data) <= 16 {
		t.Fatal("expected header and compressed payload")
	}

	originalSize := binary.BigEndian.Uint64(data[4:12])
	if originalSize != uint64(len(input)) {
		t.Fatalf("expected original size %d, got %d", len(input), originalSize)
	}

	treeLength := binary.BigEndian.Uint32(data[12:16])
	if treeLength == 0 {
		t.Fatal("expected a non-empty Huffman tree")
	}

	if len(data) <= 16+int(treeLength) {
		t.Fatal("expected a non-empty compressed payload")
	}
}

func TestEncodeAllByteValues(t *testing.T) {
	input := make([]byte, 256)
	for i := range input {
		input[i] = byte(i)
	}

	var dst bytes.Buffer

	err := Encode(bytes.NewReader(input), &dst)
	if err != nil {
		t.Fatalf("Encode returned error: %v", err)
	}

	if dst.Len() <= 16 {
		t.Fatal("expected encoded output")
	}

	originalSize := binary.BigEndian.Uint64(dst.Bytes()[4:12])
	if originalSize != 256 {
		t.Fatalf("expected original size 256, got %d", originalSize)
	}
}

func TestEncodeReadError(t *testing.T) {
	expectedErr := errors.New("read failed")

	src := errorReader{err: expectedErr}

	err := Encode(src, &bytes.Buffer{})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected read error %v, got %v", expectedErr, err)
	}
}

type errorReader struct {
	err error
}

func (r errorReader) Read([]byte) (int, error) {
	return 0, r.err
}

func TestEncodeWriteError(t *testing.T) {
	err := Encode(bytes.NewReader([]byte("hello")), failingWriter{})
	if err == nil {
		t.Fatal("expected write error")
	}
}

func TestEncodeNilReader(t *testing.T) {
	err := Encode(nil, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error for nil reader")
	}
}

func TestEncodeNilWriter(t *testing.T) {
	err := Encode(bytes.NewReader([]byte("hello")), nil)
	if err == nil {
		t.Fatal("expected error for nil writer")
	}
}

var _ io.Reader = errorReader{}
