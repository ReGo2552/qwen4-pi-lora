package main

import (
	"testing"
)

func TestPublishedLensTicks(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "+1.25", want: "5", bad: false},
		{input: "-0.50", want: "-2", bad: false},
		{input: "0.12", want: "", bad: true},
		{input: "100.25", want: "", bad: true},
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
