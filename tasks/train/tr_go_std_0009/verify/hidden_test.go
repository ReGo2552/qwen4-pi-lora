package main

import (
	"testing"
)

func TestExternalPaintRamp(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "5 0 3", want: "5,3,0", bad: false},
		{input: "0 8 4", want: "0,3,5,8", bad: false},
		{input: "255 255 2", want: "255,255", bad: false},
		{input: "-1 0 4", want: "", bad: true},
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
