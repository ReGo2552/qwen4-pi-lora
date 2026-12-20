package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutWriteCutlist(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"across hour", "59m59.9999s\t1h0m0.0009s\tgo\n1h2m3.004s\t25h1m1s\tslow\tmove\n", "1\n00:59:59,999 --> 01:00:00,000\ngo\n\n2\n01:02:03,004 --> 25:01:01,000\nslow\tmove\n\n", false},
		{"nonpositive", "1m\t1m\tbad", "", true},
		{"blank", "0s\t1s\t    ", "", true},
		{"no notes", "\n \n", "", false}} {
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
