package main

import (
	"testing"
)

func TestExternalFreeBench(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "...\n.##", want: "0,0:3", bad: false},
		{input: "....#....", want: "0,0:4", bad: false},
		{input: "#.\n..", want: "1,0:2", bad: false},
		{input: "", want: "", bad: true},
		{input: "?#", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := FreeBench(c.input)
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
