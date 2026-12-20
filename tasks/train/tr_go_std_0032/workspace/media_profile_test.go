package main

import (
	"testing"
)

func TestPublishedPaintMedia(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"ok\",\"Headers\":{\"Content-Type\":[\"application/vnd.paint+json; label=\\\"red;blue\\\"\"]}}", want: "202|ok", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Headers\":{\"Content-Type\":[\"text/plain\"]}}", want: "415|", bad: false},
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
