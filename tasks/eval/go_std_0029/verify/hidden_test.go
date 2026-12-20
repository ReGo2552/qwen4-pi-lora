package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutWriteVisits(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"anchor", "2024-01-31 4\n", "2024-01-31\n2024-02-29\n2024-03-31\n2024-04-30\n", false},
		{"year boundary", "2023-12-30 4\n", "2023-12-30\n2024-01-30\n2024-02-29\n2024-03-30\n", false},
		{"non leap", "2023-01-29 3\n2023-04-02 1", "2023-01-29\n2023-02-28\n2023-03-29\n2023-04-02\n", false},
		{"invalid", "2023-02-29 1", "", true}} {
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
