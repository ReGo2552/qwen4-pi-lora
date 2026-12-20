package main

import (
	"testing"
)

func TestPublishedTilePosition(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "3 2 4", want: "2,1", bad: false},
		{input: "3 2 1", want: "0,0", bad: false},
		{input: "0 2 1", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := TilePosition(c.input)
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
