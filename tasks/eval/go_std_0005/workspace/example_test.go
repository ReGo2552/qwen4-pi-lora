package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesBucketReadings(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"midday", "120\n2030-07-04T12:00:00Z 3\n", "2030-07-04 3\n", false},
		{"invalid time", "0\nyesterday 4\n", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := BucketReadings(strings.NewReader(tc.input), &got)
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
