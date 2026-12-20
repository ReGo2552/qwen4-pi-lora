package main

import (
	"testing"
)

func TestPublishedStencilHints(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/sheet?marks=1\",\"Inspect\":[\"Link\"]}", want: "200|</base.css>; rel=preload; as=style;</marks.svg>; rel=preload; as=image|sheet", bad: false},
		{input: "{\"Path\":\"/sheet\",\"Inspect\":[\"Link\"]}", want: "200|</base.css>; rel=preload; as=style|sheet", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := StencilHints(c.input)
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
