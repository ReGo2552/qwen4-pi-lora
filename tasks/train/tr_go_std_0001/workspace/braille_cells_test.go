package main

import (
	"testing"
)

func TestPublishedEmbossCells(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "1", want: "⠁", bad: false},
		{input: "21 -", want: "⠃⠀", bad: false},
		{input: "11", want: "", bad: true},
		{input: "", want: "", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := EmbossCells(c.input)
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
