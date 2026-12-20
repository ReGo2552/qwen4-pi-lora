package main

import (
	"testing"
)

func TestPublishedSeparatedSheet(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "[[\"a;b\", \"x\"], [\"be\\\"ll\", \"3\"]]", want: "\"a;b\";x\n\"be\"\"ll\";3\n", bad: false},
		{input: "[]", want: "", bad: false},
		{input: "{}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SeparatedSheet(c.input)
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
