package main

import (
	"testing"
)

func TestExternalMarkerDepth(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "()().", want: "1", bad: false},
		{input: "((()))", want: "3", bad: false},
		{input: "())(", want: "", bad: true},
		{input: "(x)", want: "", bad: true},
		{input: "...", want: "0", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := MarkerDepth(c.input)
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
