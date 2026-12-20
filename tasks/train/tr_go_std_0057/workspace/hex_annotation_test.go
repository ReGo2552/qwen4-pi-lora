package main

import (
	"testing"
)

func TestPublishedHexTape(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "0a FF # ff\n 1b", want: "0AFF1B", bad: false},
		{input: "a b", want: "", bad: true},
		{input: "# note", want: "", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := HexTape(c.input)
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
