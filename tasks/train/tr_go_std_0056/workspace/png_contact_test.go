package main

import (
	"testing"
)

func TestPublishedPosterShape(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "iVBORw0KGgoAAAANSUhEUgAAAAMAAAADCAIAAADZSiLoAAAAF0lEQVR4nGNkYGhgYGBgYGBgYoABBAsADfgAhm1rWtMAAAAASUVORK5CYII=", want: "3x3 square", bad: false},
		{input: "iVBORw0KGgoAAAANSUhEUgAAAAQAAAACCAIAAADwyuo0AAAAEklEQVR4nGNkYGhggAEmBiQAAAvOAIQxUeGoAAAAAElFTkSuQmCC", want: "4x2 landscape", bad: false},
		{input: "bm8=", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := PosterShape(c.input)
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
