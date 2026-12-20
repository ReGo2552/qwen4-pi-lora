package main

import (
	"testing"
)

func TestPublishedLoomPeriod(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "red blue red blue", want: "red blue", bad: false},
		{input: "wax teal wax", want: "wax teal wax", bad: false},
		{input: "", want: "", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LoomPeriod(c.input)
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
