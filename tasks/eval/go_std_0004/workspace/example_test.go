package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesWriteRanges(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"disjoint", "1..2\n9..10\n", "1..2\n9..10\n", false},
		{"bad", "1..0\n", "", true}} {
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
