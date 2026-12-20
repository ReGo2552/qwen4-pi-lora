package main

import (
	"testing"
)

func TestPublishedLiteralBytes(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "\"я\"\n\"a\\nb\"", want: "2,3", bad: false},
		{input: "`\\t`", want: "2", bad: false},
		{input: "'a'", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LiteralBytes(c.input)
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
