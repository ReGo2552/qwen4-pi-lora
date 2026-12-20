package main

import (
	"testing"
)

func TestExternalLoomPeriod(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "a a a", want: "a", bad: false},
		{input: "1 2 3 1 2 3", want: "1 2 3", bad: false},
		{input: "a b c a b", want: "a b c a b", bad: false},
		{input: "ж ё ж ё", want: "ж ё", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LoomPeriod(c.input)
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
