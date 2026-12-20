package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesWrapMarquee(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"simple", "5\na bb c\n", "a bb\nc\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WrapMarquee(strings.NewReader(tc.input), &got)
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
