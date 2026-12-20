package main

import (
	"testing"
)

func TestPublishedChangedTiles(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"a/p\":\"red\",\"b/p\":\"ink\",\"a/q\":\"ok\",\"b/q\":\"ok\"},\"At\":\"a\",\"Key\":\"b\"}", want: "p", bad: false},
		{input: "{\"Files\":{\"a/r\":\"x\",\"b/s\":\"x\"},\"At\":\"a\",\"Key\":\"b\"}", want: "", bad: false},
		{input: "{\"Files\":{},\"At\":\"a\",\"Key\":\"b\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ChangedTiles(c.input)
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
