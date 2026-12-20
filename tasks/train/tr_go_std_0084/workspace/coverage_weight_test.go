package main

import (
	"testing"
)

func TestPublishedCoveredStatements(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "mode: count\npkg/x.go:1.1,2.1 3 40\npkg/x.go:3.1,4.1 5 0", want: "3/8", bad: false},
		{input: "mode: set\n", want: "0/0", bad: false},
		{input: "mode: x", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CoveredStatements(c.input)
			if c.bad {
				if err == nil {
					t.Fatalf("input %q: expected error, got %q", c.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("input %q: %v", c.input, err)
			}
			if got != c.want {
				t.Errorf("input %q: got %q, want %q", c.input, got, c.want)
			}
		})
	}
}
