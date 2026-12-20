package main

import (
	"testing"
)

func TestExternalFaderLabel(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "1", want: "0.4%", bad: false},
		{input: "127", want: "49.8%", bad: false},
		{input: "254", want: "99.6%", bad: false},
		{input: "2.5", want: "", bad: true},
		{input: "-1", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := FaderLabel(c.input)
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
