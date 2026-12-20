package main

import (
	"testing"
)

func TestPublishedJobReceipt(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Headers\":{\"Prefer\":[\"respond-async\",\"RETURN=MINIMAL\"]},\"Inspect\":[\"Location\",\"Preference-Applied\"]}", want: "201|/jobs/7|return=minimal|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\"}", want: "201|job 7", bad: false},
		{input: "{\"Path\":\"/\",\"Inspect\":[\"Allow\"]}", want: "405|POST|", bad: false},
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
