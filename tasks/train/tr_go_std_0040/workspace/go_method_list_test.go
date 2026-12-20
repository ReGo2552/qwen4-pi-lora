package main

import (
	"testing"
)

func TestPublishedExportedMethods(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "package p; type T int;func Top(){};func(T) Play(){}", want: "Play", bad: false},
		{input: "package p;func x(){}", want: "", bad: false},
		{input: "not go", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ExportedMethods(c.input)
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
