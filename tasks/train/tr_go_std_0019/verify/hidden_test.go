package main

import (
	"testing"
)

func TestExternalFolioNumber(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "MCMXCIV", want: "1994", bad: false},
		{input: "MMMCMXCIX", want: "3999", bad: false},
		{input: "IXIX", want: "", bad: true},
		{input: "MMMM", want: "", bad: true},
		{input: "", want: "", bad: true},
		{input: "iv", want: "", bad: true},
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
