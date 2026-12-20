package main

import (
	"testing"
)

func TestExternalJobReceipt(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Headers\":{\"Prefer\":[\"x, return=minimal\"]},\"Inspect\":[\"Preference-Applied\"]}", want: "201|return=minimal|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Headers\":{\"Prefer\":[\"x-return=minimal\"]},\"Inspect\":[\"Location\"]}", want: "201|/jobs/7|job 7", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"PUT\",\"Inspect\":[\"Location\",\"Allow\"]}", want: "405||POST|", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := JobReceipt(c.input)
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
