package main

import (
	"testing"
)

func TestExternalLensTicks(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "-1.75", want: "-7", bad: false},
		{input: "100", want: "400", bad: false},
		{input: "0.5", want: "2", bad: false},
		{input: ".25", want: "", bad: true},
		{input: "1.", want: "", bad: true},
		{input: "2.750", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LensTicks(c.input)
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
