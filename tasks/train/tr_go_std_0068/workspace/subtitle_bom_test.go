package main

import (
	"testing"
)

func TestPublishedCaptionUTF16(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "//5OAG8A", want: "No", bad: false},
		{input: "/v8A6SZq", want: "é♪", bad: false},
		{input: "//4A2A==", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CaptionUTF16(c.input)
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
