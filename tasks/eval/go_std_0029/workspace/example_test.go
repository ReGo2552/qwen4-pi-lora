package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesWriteVisits(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"ordinary", "2024-06-11 3\n", "2024-06-11\n2024-07-11\n2024-08-11\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WriteVisits(strings.NewReader(tc.input), &got)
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
