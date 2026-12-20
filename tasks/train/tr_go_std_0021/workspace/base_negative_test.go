package main

import (
	"testing"
)

func TestPublishedTokenRadix(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "-1", want: "11", bad: false},
		{input: "2", want: "110", bad: false},
		{input: "0", want: "0", bad: false},
		{input: "4", want: "100", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := TokenRadix(c.input)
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
