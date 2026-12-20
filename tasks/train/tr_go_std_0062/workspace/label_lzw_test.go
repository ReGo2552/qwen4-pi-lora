package main

import (
	"testing"
)

func TestPublishedLabelLZW(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "gBBIRDgI", want: "ABC", bad: false},
		{input: "gEBA", want: "", bad: false},
		{input: "gA==", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LabelLZW(c.input)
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
