package main

import (
	"testing"
)

func TestExternalTilePosition(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "4 3 8", want: "0,1", bad: false},
		{input: "4 3 12", want: "3,2", bad: false},
		{input: "1 3 3", want: "0,2", bad: false},
		{input: "2 2 5", want: "", bad: true},
		{input: "x y 1", want: "", bad: true},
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
