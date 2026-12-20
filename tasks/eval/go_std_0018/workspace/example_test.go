package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesWriteSheet(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"rectangle", "A,B\n1,2\n", "A,1\nB,2\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WriteSheet(strings.NewReader(tc.input), &got)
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
