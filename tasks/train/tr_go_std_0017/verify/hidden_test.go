package main

import (
	"testing"
)

func TestExternalCountStitches(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "10P2KPK", want: "3:11", bad: false},
		{input: "100K", want: "100:0", bad: false},
		{input: "01K", want: "", bad: true},
		{input: "K101P", want: "", bad: true},
		{input: "kk", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CountStitches(c.input)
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
