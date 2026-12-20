package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutAllocateStalls(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"exact tie", "2\nz 1\na 1\nm 1\n", "a\t1\nm\t1\nz\t0\n", false},
		{"largest remainder", "7\na 1\nz 5\np 4\nn 0\n", "a\t1\nn\t0\np\t3\nz\t3\n", false},
		{"all empty", "0\nz 0\n", "z\t0\n", false},
		{"impossible", "4\nx 0\n", "", true},
		{"duplicate", "1\nx 1\nx 1", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := AllocateStalls(strings.NewReader(tc.input), &got)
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
