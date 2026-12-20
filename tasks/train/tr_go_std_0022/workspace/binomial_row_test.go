package main

import (
	"testing"
)

func TestPublishedQuiltRow(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "4", want: "1 4 6 4 1", bad: false},
		{input: "0", want: "1", bad: false},
		{input: "121", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := QuiltRow(c.input)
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
