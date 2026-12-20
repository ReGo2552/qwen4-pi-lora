package main

import (
	"testing"
)

func TestExternalProofRedirect(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"é/2?\",\"Inspect\":[\"Location\"]}", want: "303|/proof?title=%C3%A9%2F2%3F|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"PATCH\",\"Body\":\"a\",\"Inspect\":[\"Location\"]}", want: "405||", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"one\",\"Inspect\":[\"Location\"]}", want: "303|/proof?title=one|", bad: false},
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
