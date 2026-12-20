package main

import (
	"testing"
)

func TestPublishedWeightedPivot(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "90:1 10:1", want: "10", bad: false},
		{input: "2:1 8:2", want: "8", bad: false},
		{input: "1:0", want: "", bad: true},
		{input: "", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := WeightedPivot(c.input)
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
