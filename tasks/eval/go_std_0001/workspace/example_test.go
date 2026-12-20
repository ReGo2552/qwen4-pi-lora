package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesWriteInventory(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"simple", "item,delta\nbook,3\nbook,-1\n", "book,2\n", false},
		{"only header", "item,delta\n", "", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WriteInventory(strings.NewReader(tc.input), &got)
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
