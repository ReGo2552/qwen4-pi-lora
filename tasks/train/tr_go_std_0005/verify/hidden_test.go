package main

import (
	"testing"
)

func TestExternalNoteNumber(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "B#3", want: "60", bad: false},
		{input: "Gb0", want: "18", bad: false},
		{input: "G8", want: "115", bad: false},
		{input: "c4", want: "", bad: true},
		{input: "D##4", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := NoteNumber(c.input)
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
