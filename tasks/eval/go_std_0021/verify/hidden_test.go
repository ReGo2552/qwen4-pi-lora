package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutSortReleases(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"numeric pre", "1.0.0-rc.11\n1.0.0-rc.2\n1.0.0\n1.0.0-rc\n", "1.0.0-rc\n1.0.0-rc.2\n1.0.0-rc.11\n1.0.0\n", false},
		{"priority ties", "1.0.0+b\n1.0.0+02\n1.0.0-A\n1.0.0-9\n", "1.0.0-9\n1.0.0-A\n1.0.0+b\n1.0.0+02\n", false},
		{"large", "102233720368547758080.0.0\n2.0.0\n", "2.0.0\n102233720368547758080.0.0\n", false},
		{"invalid", "2.0.0-01\n", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := SortReleases(strings.NewReader(tc.input), &got)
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
