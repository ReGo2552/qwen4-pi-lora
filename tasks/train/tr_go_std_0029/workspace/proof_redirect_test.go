package main

import (
	"testing"
)

func TestPublishedProofRedirect(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" A+B & C \",\"Inspect\":[\"Location\"]}", want: "303|/proof?title=A%2BB+%26+C|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"  \"}", want: "422|", bad: false},
		{input: "{\"Path\":\"/\"}", want: "405|", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ProofRedirect(c.input)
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
