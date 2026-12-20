package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesAllocateStalls(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"whole shares", "6\ntea 1\npie 2\n", "pie\t4\ntea\t2\n", false}} {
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
