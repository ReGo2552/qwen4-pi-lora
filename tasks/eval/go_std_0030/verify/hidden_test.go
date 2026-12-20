package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutRouteLabels(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"reprioritize stable", "PUT A 0\nPUT B 5\nPUT C 5\nPUT A 5\nPOP\nPOP\nPOP\n", "A\nB\nC\n", false},
		{"reinsertion fresh", "PUT A -1\nPUT B -1\nCANCEL A\nPUT A -1\nCANCEL X\nPOP\nPOP\nPOP\n", "B\nA\n-\n", false},
		{"lower", "PUT M 5\nPUT L 4\nPUT M 0\nPOP\nPOP\n", "L\nM\n", false},
		{"malformed", "PUT x notanint", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := RouteLabels(strings.NewReader(tc.input), &got)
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
