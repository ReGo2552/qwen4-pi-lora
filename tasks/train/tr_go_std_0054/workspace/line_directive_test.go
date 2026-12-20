package main

import (
	"testing"
)

func TestPublishedMappedPosition(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"x.go\":\"package p\\n//line page.go:40:1\\nvar Tint int\\n\"},\"At\":\"x.go\",\"Key\":\"Tint\"}", want: "40:5", bad: false},
		{input: "{\"Files\":{\"x.go\":\"package p\\nvar Note int\"},\"At\":\"x.go\",\"Key\":\"Note\"}", want: "2:5", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := MappedPosition(c.input)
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
