package main

import (
	"testing"
)

func TestExternalContentsPage(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"box/volume\":\"pages/q\\n\",\"box/pages/q\":\" x \\n\"},\"At\":\"box/volume\",\"Key\":\"\"}", want: " x \n", bad: false},
		{input: "{\"Files\":{\"set/ls\":\"\"},\"At\":\"set/ls\",\"Key\":\"\"}", want: "", bad: false},
		{input: "{\"Files\":{\"ls\":\"../other\",\"other\":\"no\"},\"At\":\"ls\",\"Key\":\"\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ContentsPage(c.input)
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
