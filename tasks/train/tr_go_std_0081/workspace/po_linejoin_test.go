package main

import (
	"testing"
)

func TestPublishedMessageEntries(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "msgstr \"\"\nmsgstr \"A\"\n\"B\"", want: "[\"\",\"AB\"]", bad: false},
		{input: "msgstr \"hi\"", want: "[\"hi\"]", bad: false},
		{input: "\"loose\"", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := MessageEntries(c.input)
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
