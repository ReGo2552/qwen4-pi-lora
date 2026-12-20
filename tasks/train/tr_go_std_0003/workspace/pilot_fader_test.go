package main

import (
	"testing"
)

func TestPublishedFaderLabel(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "128", want: "50.2%", bad: false},
		{input: " 0 ", want: "0.0%", bad: false},
		{input: "255", want: "100.0%", bad: false},
		{input: "256", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := FaderLabel(c.input)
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
