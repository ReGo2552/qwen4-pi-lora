package main

import (
	"testing"
)

func TestPublishedFoldPoint(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "10|6|10", want: "2", bad: false},
		{input: "10|6 4|9", want: "3", bad: false},
		{input: "9|4|1", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := FoldPoint(c.input)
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
