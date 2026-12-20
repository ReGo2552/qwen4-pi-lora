package main

import (
	"testing"
)

func TestPublishedMirrorBuild(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"a.go\":\"//go:build art && !draft\\n\\npackage p\"},\"At\":\"a.go\",\"Key\":\"art\"}", want: "included", bad: false},
		{input: "{\"Files\":{\"a.go\":\"//go:build art && !draft\\npackage p\"},\"At\":\"a.go\",\"Key\":\"art,draft\"}", want: "skipped", bad: false},
		{input: "{\"Files\":{\"a.go\":\"package p\"},\"At\":\"a.go\",\"Key\":\"\"}", want: "included", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := MirrorBuild(c.input)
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
