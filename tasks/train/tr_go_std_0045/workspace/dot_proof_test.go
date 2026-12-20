package main

import (
	"testing"
)

func TestPublishedProofBlock(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "one\r\n..lead\r\n.\r\nnext", want: "one\n.lead\n", bad: false},
		{input: ".\r\n", want: "", bad: false},
		{input: "one\n", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ProofBlock(c.input)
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
