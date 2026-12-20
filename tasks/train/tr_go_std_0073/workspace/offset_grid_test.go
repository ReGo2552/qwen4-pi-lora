package main

import (
	"testing"
)

func TestPublishedSnapOffsets(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "1s\n500ms\n-500ms", want: "1s\n-1s", bad: false},
		{input: "250ms\n110ms", want: "0s", bad: false},
		{input: "0s\n1s", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SnapOffsets(c.input)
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
