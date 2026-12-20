package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesResolveProfiles(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"inherit", "[default]\npaper=A4\n[copy]\nink=K\n", "copy.ink=K\ncopy.paper=A4\n", false},
		{"unscoped", "x=y\n", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := ResolveProfiles(strings.NewReader(tc.input), &got)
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
