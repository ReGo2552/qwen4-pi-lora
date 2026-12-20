package main

import (
	"testing"
)

func TestPublishedSpoolHex(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "5sdp", want: "414243", bad: false},
		{input: "z", want: "00000000", bad: false},
		{input: "", want: "", bad: false},
		{input: "v", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SpoolHex(c.input)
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
