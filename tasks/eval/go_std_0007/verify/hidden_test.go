package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutTotalAmounts(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"negatives and tenths", "a -0.5\na 0.1\nb +2.3\na -1.02\n", "a -1.42\nb 2.30\n", false},
		{"zero", "x -3.70\nx +3.7\n", "x 0.00\n", false},
		{"no fraction", "x 4.\n", "", true},
		{"too precise", "y 1.005\n", "", true},
		{"too large", "x 123456789\n", "", true},
		{"missing integer", "x .5\n", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := TotalAmounts(strings.NewReader(tc.input), &got)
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
