package main

import (
	"testing"
)

func TestPublishedCabinetHelp(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"doc/index.txt\":\"overview\",\"doc/ink/index.txt\":\"\"},\"At\":\"doc\",\"Key\":\"ink\"}", want: "", bad: false},
		{input: "{\"Files\":{\"doc/index.txt\":\"fallback\"},\"At\":\"doc\",\"Key\":\"ink\"}", want: "fallback", bad: false},
		{input: "{\"Files\":{\"doc/x/index.txt/n\":\"n\",\"doc/index.txt\":\"bad\"},\"At\":\"doc\",\"Key\":\"x\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CabinetHelp(c.input)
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
