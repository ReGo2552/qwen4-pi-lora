package main

import (
	"testing"
)

func TestPublishedBenchColumns(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "goarch: amd64\nBenchmarkInk-4 500 2 B/op 8.50 ns/op", want: "BenchmarkInk-4=8.50", bad: false},
		{input: "PASS\n", want: "", bad: false},
		{input: "BenchmarkBad 1 4", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := BenchColumns(c.input)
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
