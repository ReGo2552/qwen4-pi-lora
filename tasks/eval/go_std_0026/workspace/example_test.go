package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesWriteCutlist(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"short", "0s\t1.2009s\tslide\n", "1\n00:00:00,000 --> 00:00:01,200\nslide\n\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WriteCutlist(strings.NewReader(tc.input), &got)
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
