package main

import (
	"testing"
)

func TestPublishedProofParts(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "[{\"Name\":\"clip\",\"Filename\":\"note.txt\",\"Text\":\"hi\"},{\"Name\":\"clip\",\"Text\":\"end\"}]", want: "[[\"clip\",\"note.txt\",\"hi\"],[\"clip\",\"\",\"end\"]]", bad: false},
		{input: "[]", want: "[]", bad: false},
		{input: "[{\"Name\":\"\"}]", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ProofParts(c.input)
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
