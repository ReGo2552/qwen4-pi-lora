package main

import (
	"testing"
)

func TestPublishedFolioNumber(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "XLIX", want: "49", bad: false},
		{input: "IIII", want: "", bad: true},
		{input: "IXV", want: "", bad: true},
		{input: "IC", want: "", bad: true},
		{input: "I", want: "1", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := FolioNumber(c.input)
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
