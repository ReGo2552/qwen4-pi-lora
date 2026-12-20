package main

import (
	"testing"
)

func TestExternalPrintGutter(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "18 0 3", want: "0:18", bad: false},
		{input: "51 7 11", want: "7:51", bad: false},
		{input: "51 7 12", want: "0:44", bad: false},
		{input: "1 0 0", want: "", bad: true},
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
