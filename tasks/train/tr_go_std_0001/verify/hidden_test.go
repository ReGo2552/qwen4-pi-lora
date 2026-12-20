package main

import (
	"testing"
)

func TestExternalEmbossCells(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "8", want: "⢀", bad: false},
		{input: "12345678", want: "⣿", bad: false},
		{input: "53 6", want: "⠔⠠", bad: false},
		{input: "0", want: "", bad: true},
		{input: "1-", want: "", bad: true},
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
