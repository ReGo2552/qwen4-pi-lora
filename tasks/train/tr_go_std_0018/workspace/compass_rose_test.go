package main

import (
	"testing"
)

func TestPublishedRosePoint(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "23", want: "NE", bad: false},
		{input: "22", want: "N", bad: false},
		{input: "-45", want: "NW", bad: false},
		{input: "200001", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := RosePoint(c.input)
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
