package main

import (
	"testing"
)

func TestExternalDialDelta(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "180 0", want: "180", bad: false},
		{input: "10 350", want: "-20", bad: false},
		{input: "123 123", want: "0", bad: false},
		{input: "0 181", want: "-179", bad: false},
		{input: "-1 0", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := DialDelta(c.input)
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
