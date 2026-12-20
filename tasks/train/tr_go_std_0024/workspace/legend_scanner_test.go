package main

import (
	"testing"
)

func TestPublishedLegendTokens(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "title /* unit */ = \"A B\"", want: "ID:title\nEQ\nSTR:\"A B\"", bad: false},
		{input: "text = `// sample`", want: "ID:text\nEQ\nSTR:\"// sample\"", bad: false},
		{input: "id +", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LegendTokens(c.input)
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
