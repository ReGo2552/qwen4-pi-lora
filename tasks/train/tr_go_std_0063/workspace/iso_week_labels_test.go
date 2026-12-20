package main

import (
	"testing"
)

func TestPublishedWeekLabels(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "2021-01-01\n2021-01-04", want: "2020-W53\n2021-W01", bad: false},
		{input: "2024-02-29", want: "2024-W09", bad: false},
		{input: "2023-02-29", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := WeekLabels(c.input)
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
