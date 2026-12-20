package main

import (
	"testing"
)

func TestExternalSheetLocation(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/map.svg?scale=4\",\"Inspect\":[\"Content-Location\"]}", want: "200|/map.svg?scale=4|svg:4", bad: false},
		{input: "{\"Path\":\"/maps\",\"Inspect\":[\"Content-Location\"]}", want: "404||", bad: false},
		{input: "{\"Path\":\"/map?scale=1&scale=1\",\"Inspect\":[\"Content-Location\"]}", want: "400||", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SheetLocation(c.input)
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
