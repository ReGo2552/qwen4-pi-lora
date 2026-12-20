package main

import (
	"testing"
)

func TestPublishedBrightSample(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "P3 2 1 4 0 2 0 1 0 1", want: "0,0", bad: false},
		{input: "P3 # postcard\n1 2 8 0 0 0 8 1 0", want: "0,1", bad: false},
		{input: "P3 1 1 2 3 0 0", want: "", bad: true},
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
