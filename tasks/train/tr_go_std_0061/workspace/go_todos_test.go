package main

import (
	"testing"
)

func TestPublishedCommentMarks(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "package p\n// TODO x\n// TODO y\nvar S=\"TODO\"", want: "2", bad: false},
		{input: "package p\n/* XTODO */\nvar N=1", want: "0", bad: false},
		{input: "oops", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CommentMarks(c.input)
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
