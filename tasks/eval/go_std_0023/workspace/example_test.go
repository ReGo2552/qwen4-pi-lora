package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesRollUpGroups(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"one edge", "[{\"id\":\"R\",\"count\":1},{\"id\":\"S\",\"parent\":\"R\",\"count\":4}]", "R\t5\nS\t4\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := RollUpGroups(strings.NewReader(tc.input), &got)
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
