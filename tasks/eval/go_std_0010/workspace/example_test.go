package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesDecodeFrames(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"two", "\u0000\u0001A\u0000\u0002xy", "41\n7879\n", false},
		{"zero", "\u0000\u0000", "\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := DecodeFrames(strings.NewReader(tc.input), &got)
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
