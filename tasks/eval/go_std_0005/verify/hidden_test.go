package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutBucketReadings(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"midnight positive", "330\n2030-01-01T22:40:00Z 9\n2030-01-02T03:40:00+05:30 -4\n", "2030-01-02 5\n", false},
		{"negative boundary", "-180\n2030-03-01T02:30:00Z 5\n2030-02-28T22:00:00-03:00 1\n", "2030-02-28 6\n", false},
		{"bad zone", "900\n", "", true},
		{"missing", "", "", true},
		{"blank after zone", "0\n\n", "", false}} {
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
