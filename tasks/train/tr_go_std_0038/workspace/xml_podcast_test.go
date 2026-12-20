package main

import (
	"testing"
)

func TestPublishedEpisodeXML(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: " A \nB", want: "<show><episode title=\"A\"></episode><episode title=\"B\"></episode></show>", bad: false},
		{input: "", want: "<show></show>", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := EpisodeXML(c.input)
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
