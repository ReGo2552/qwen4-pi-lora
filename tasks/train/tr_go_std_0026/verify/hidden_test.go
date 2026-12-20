package main

import (
	"testing"
)

func TestExternalCoolingReply(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/?now=999999999&ready=1000000000\",\"Inspect\":[\"Retry-After\"]}", want: "503|1|cooling", bad: false},
		{input: "{\"Path\":\"/?now=7&ready=1\",\"Inspect\":[\"Retry-After\"]}", want: "200||ready", bad: false},
		{input: "{\"Path\":\"/?now=4\"}", want: "400|", bad: false},
		{input: "{\"Path\":\"/?ready=x&now=7\"}", want: "400|", bad: false},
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
