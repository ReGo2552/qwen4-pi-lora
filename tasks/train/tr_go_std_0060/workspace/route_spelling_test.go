package main

import (
	"testing"
)

func TestPublishedSpelledPath(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "/set/a%2Fb?size=4", want: "/set/a%2Fb", bad: false},
		{input: "/two/parts#note", want: "/two/parts", bad: false},
		{input: "http://other/map", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SpelledPath(c.input)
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
