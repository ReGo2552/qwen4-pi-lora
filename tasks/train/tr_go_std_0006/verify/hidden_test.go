package main

import (
	"testing"
)

func TestExternalOffcut(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "50 0|3 10", want: "37", bad: false},
		{input: "18 2|3 4 5", want: "2", bad: false},
		{input: "10 1|", want: "", bad: true},
		{input: "0 1|1", want: "", bad: true},
		{input: "5 0|0", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := Offcut(c.input)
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
