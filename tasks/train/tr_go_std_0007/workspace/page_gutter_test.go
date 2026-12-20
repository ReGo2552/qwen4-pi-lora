package main

import (
	"testing"
)

func TestPublishedPrintGutter(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "100 12 1", want: "12:100", bad: false},
		{input: "100 12 2", want: "0:88", bad: false},
		{input: "8 8 1", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := PrintGutter(c.input)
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
