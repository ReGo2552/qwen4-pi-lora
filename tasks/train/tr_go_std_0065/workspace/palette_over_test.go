package main

import (
	"testing"
)

func TestPublishedSwatchOver(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"fg\":[255,0,0,0],\"bg\":[0,0,255]}", want: "#0000ff", bad: false},
		{input: "{\"fg\":[250,2,1,255],\"bg\":[0,0,0]}", want: "#fa0201", bad: false},
		{input: "{}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SwatchOver(c.input)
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
