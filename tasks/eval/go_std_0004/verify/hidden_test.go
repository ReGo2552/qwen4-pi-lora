package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutWriteRanges(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"touching and nested", "6..8\n1..5\n2..3\n8..9\n", "1..9\n", false},
		{"equal starts", "4..12\n4..6\n5..5\n", "4..12\n", false},
		{"bounds", "1000000..1000000\n 0 .. 0\n\n", "0..0\n1000000..1000000\n", false},
		{"upper", "0..1000001\n", "", true},
		{"delimiter", "2...3\n", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WriteRanges(strings.NewReader(tc.input), &got)
			if tc.bad {
				if err == nil {
					t.Fatalf("expected invalid input, got %q", got.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.String() != tc.want {
				t.Errorf("got %q; want %q", got.String(), tc.want)
			}
		})
	}
}
