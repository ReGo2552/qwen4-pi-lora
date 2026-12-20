package main

import (
	"testing"
)

func TestExternalTallyBars(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "||||/||||/|", want: "11", bad: false},
		{input: "|||| |", want: "5", bad: false},
		{input: "|||||", want: "", bad: true},
		{input: "||||//", want: "", bad: true},
		{input: "| /", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := TallyBars(c.input)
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
