package main

import (
	"testing"
)

func TestPublishedSheetLocation(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/map?scale=2\",\"Inspect\":[\"Content-Location\"]}", want: "200|/map.svg?scale=2|svg:2", bad: false},
		{input: "{\"Path\":\"/map.txt\",\"Inspect\":[\"Content-Location\"]}", want: "200|/map.txt?scale=1|txt:1", bad: false},
		{input: "{\"Path\":\"/map?scale=3\",\"Inspect\":[\"Content-Location\"]}", want: "400||", bad: false},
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
