package main

import (
	"testing"
)

func TestPublishedProfileStates(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "goroutine 8 [select, 10 minutes]:\nruntime.x()\n\ngoroutine 2 [running]:", want: "running=1\nselect=1", bad: false},
		{input: "goroutine 3 [chan receive]:\nfile:17", want: "chan receive=1", bad: false},
		{input: "goroutine gone [idle]:", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ProfileStates(c.input)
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
