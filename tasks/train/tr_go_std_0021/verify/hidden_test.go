package main

import (
	"testing"
)

func TestExternalTokenRadix(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "-5", want: "1111", bad: false},
		{input: "7", want: "11011", bad: false},
		{input: "-2", want: "10", bad: false},
		{input: "1", want: "1", bad: false},
		{input: "1000001", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := TokenRadix(c.input)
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
