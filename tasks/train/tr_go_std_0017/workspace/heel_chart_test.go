package main

import (
	"testing"
)

func TestPublishedCountStitches(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "2KPK", want: "3:1", bad: false},
		{input: "P", want: "0:1", bad: false},
		{input: "3", want: "", bad: true},
		{input: "", want: "0:0", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CountStitches(c.input)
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
