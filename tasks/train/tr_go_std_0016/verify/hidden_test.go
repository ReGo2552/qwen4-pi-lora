package main

import (
	"testing"
)

func TestExternalBrightSample(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "P3 2 2 9 1 2 3 2 2 2 6 1 0 6 1 0", want: "0,1", bad: false},
		{input: "P3 1 1 65535 1 65535 2", want: "0,0", bad: false},
		{input: "P3 2 1 3 0 1", want: "", bad: true},
		{input: "P6 1 1 2 0 0 0", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := BrightSample(c.input)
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
