package main

import (
	"testing"
)

func TestPublishedPaintRamp(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "0 5 3", want: "0,3,5", bad: false},
		{input: "7 3 3", want: "7,5,3", bad: false},
		{input: "1 2 1", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := PaintRamp(c.input)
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
