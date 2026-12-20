package main

import (
	"testing"
)

func TestPublishedOffcut(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "20 2 | 9 9", want: "0", bad: false},
		{input: "12 3|12", want: "0", bad: false},
		{input: "5 1|3 3", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := Offcut(c.input)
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
