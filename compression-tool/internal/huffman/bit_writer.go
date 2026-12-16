package huffman

import "io"

type bitWriter struct {
	w           io.Writer
	currentByte byte
	filledBits  uint8
}

func newBitWriter(w io.Writer) *bitWriter {
	return &bitWriter{w: w}
}

func (b *bitWriter) writeBit(bit bool) error {
	b.currentByte <<= 1

	if bit {
		b.currentByte |= 1
	}

	b.filledBits++

	if b.filledBits == 8 {
		if err := writeAll(b.w, []byte{b.currentByte}); err != nil {
			return err
		}

		b.currentByte = 0
		b.filledBits = 0
	}

	return nil
}

func (b *bitWriter) flush() error {
	if b.filledBits == 0 {
		return nil
	}

	b.currentByte <<= (8 - b.filledBits)

	if err := writeAll(b.w, []byte{b.currentByte}); err != nil {
		return err
	}

	b.currentByte = 0
	b.filledBits = 0

	return nil
}
