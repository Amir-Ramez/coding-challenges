package main

import (
	"strings"
	"testing"
)

func TestCountFrequencies(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[byte]int
	}{
		{
			name:     "empty string",
			input:    "",
			expected: map[byte]int{},
		},
		{
			name:  "single character",
			input: "a",
			expected: map[byte]int{
				'a': 1,
			},
		},
		{
			name:  "repeated characters",
			input: "aaaaa",
			expected: map[byte]int{
				'a': 5,
			},
		},
		{
			name:  "multiple characters",
			input: "aaabbc",
			expected: map[byte]int{
				'a': 3,
				'b': 2,
				'c': 1,
			},
		},
		{
			name:  "spaces and punctuation",
			input: "hello, world!",
			expected: map[byte]int{
				'h': 1,
				'e': 1,
				'l': 3,
				'o': 2,
				',': 1,
				' ': 1,
				'w': 1,
				'r': 1,
				'd': 1,
				'!': 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.input)

			got, err := countFrequencies(reader)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != len(tt.expected) {
				t.Fatalf(
					"expected %d unique bytes, got %d",
					len(tt.expected),
					len(got),
				)
			}

			for ch, want := range tt.expected {
				if got[ch] != want {
					t.Errorf(
						"byte %q: expected %d, got %d",
						ch,
						want,
						got[ch],
					)
				}
			}
		})
	}
}
