package main

import (
	"testing"
)

func TestExternalPaintMedia(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"raw\",\"Headers\":{\"Content-Type\":[\"APPLICATION/VND.PAINT+JSON\"]}}", want: "202|raw", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Headers\":{\"Content-Type\":[\"application/vnd.paint+json;broken\"]}}", want: "415|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"GET\"}", want: "405|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\"}", want: "415|", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := PaintMedia(c.input)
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
