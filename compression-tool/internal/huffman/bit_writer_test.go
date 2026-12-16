package huffman

import (
	"bytes"
	"testing"
)

func TestBitWriter(t *testing.T) {
	tests := []struct {
		name     string
		bits     string
		expected []byte
	}{
		{
			name:     "full byte",
			bits:     "10101010",
			expected: []byte{0b10101010},
		},
		{
			name:     "multiple bytes",
			bits:     "1010101011110000",
			expected: []byte{0b10101010, 0b11110000},
		},
		{
			name:     "partial byte",
			bits:     "101",
			expected: []byte{0b10100000},
		},
		{
			name:     "empty input",
			bits:     "",
			expected: nil,
		},
		{
			name:     "exactly eight bits",
			bits:     "11111111",
			expected: []byte{0b11111111},
		},
		{
			name:     "all zeros",
			bits:     "00000000",
			expected: []byte{0b00000000},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			bw := newBitWriter(&buf)

			for _, bit := range tt.bits {
				if err := bw.writeBit(bit == '1'); err != nil {
					t.Fatalf("writeBit() error = %v", err)
				}
			}

			if err := bw.flush(); err != nil {
				t.Fatalf("flush() error = %v", err)
			}

			if !bytes.Equal(buf.Bytes(), tt.expected) {
				t.Errorf("got %08b, want %08b", buf.Bytes(), tt.expected)
			}
		})
	}
}

func TestBitWriterPropagatesWriteError(t *testing.T) {
	bw := newBitWriter(failingWriter{})

	for i := range 8 {
		err := bw.writeBit(true)

		if i < 7 && err != nil {
			t.Fatalf("unexpected error at bit %d: %v", i, err)
		}

		if i == 7 && (err == nil || err.Error() != "write failed") {
			t.Fatalf("expected writer error, got %v", err)
		}
	}
}

func TestBitWriterFlushPropagatesWriteError(t *testing.T) {
	bw := newBitWriter(failingWriter{})

	if err := bw.writeBit(true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := bw.flush(); err == nil || err.Error() != "write failed" {
		t.Fatalf("expected writer error, got %v", err)
	}
}
