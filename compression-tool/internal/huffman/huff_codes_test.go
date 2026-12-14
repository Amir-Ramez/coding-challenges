package huffman

import "testing"

func TestHuffTreeCodes(t *testing.T) {
	tests := []struct {
		name     string
		tree     *huffTree
		expected map[byte]string
	}{
		{
			name: "single character",
			tree: newHuffTreeAsLeaf('a', 5),
			expected: map[byte]string{
				'a': "0",
			},
		},
		{
			name: "two characters",
			tree: newHuffTreeAsInternal(
				newHuffLeafNode('a', 5),
				newHuffLeafNode('b', 2),
			),
			expected: map[byte]string{
				'a': "0",
				'b': "1",
			},
		},
		{
			name: "multiple levels",
			tree: newHuffTreeAsInternal(
				newHuffLeafNode('a', 5),
				newHuffTreeAsInternal(
					newHuffLeafNode('b', 2),
					newHuffLeafNode('c', 1),
				).root,
			),
			expected: map[byte]string{
				'a': "0",
				'b': "10",
				'c': "11",
			},
		},
		{
			name:     "empty tree",
			tree:     &huffTree{},
			expected: map[byte]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.tree.codes()

			if len(got) != len(tt.expected) {
				t.Fatalf("expected %d codes, got %d",
					len(tt.expected), len(got))
			}

			for char, want := range tt.expected {
				if got[char] != want {
					t.Errorf("character %q: expected %q, got %q",
						char, want, got[char])
				}
			}
		})
	}
}
