package main

import (
	"testing"
)

func TestPublishedCoolingReply(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/?now=100&ready=115\",\"Inspect\":[\"Retry-After\"]}", want: "503|15|cooling", bad: false},
		{input: "{\"Path\":\"/?now=30&ready=30\",\"Inspect\":[\"Retry-After\"]}", want: "200||ready", bad: false},
		{input: "{\"Path\":\"/?now=-1&ready=3\"}", want: "400|", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CoolingReply(c.input)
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
