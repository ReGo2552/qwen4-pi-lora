package main

import (
	"testing"
)

func TestPublishedEndpointCards(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "[::1]:0080", want: "::1 | 80", bad: false},
		{input: "x:9", want: "x | 9", bad: false},
		{input: "host", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := EndpointCards(c.input)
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
