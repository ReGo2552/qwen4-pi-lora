package main

import (
	"testing"
)

func TestExternalFoldPoint(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "8|4 2|3", want: "1", bad: false},
		{input: "11||11", want: "11", bad: false},
		{input: "9|5|5", want: "5", bad: false},
		{input: "8|4 4|2", want: "", bad: true},
		{input: "6|3|7", want: "", bad: true},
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
