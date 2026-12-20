package main

import (
	"testing"
)

func TestPublishedBundleMethods(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "[{\"Name\":\"ink\",\"Text\":\"AB\",\"Stored\":true},{\"Name\":\"doc\",\"Text\":\"red\"}]", want: "ink:store:2\ndoc:deflate:3", bad: false},
		{input: "[]", want: "", bad: false},
		{input: "[{\"Name\":\"x\"},{\"Name\":\"x\"}]", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := BundleMethods(c.input)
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
