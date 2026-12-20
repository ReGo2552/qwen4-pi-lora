package main

import (
	"testing"
)

func TestPublishedExactConst(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "1<<80", want: "1208925819614629174706176", bad: false},
		{input: "0x20+3", want: "35", bad: false},
		{input: "\"x\"", want: "", bad: true},
		{input: "2.5", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ExactConst(c.input)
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
