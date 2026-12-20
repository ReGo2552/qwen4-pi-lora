package main

import (
	"testing"
)

func TestExternalPanChannel(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"PATCH\",\"Body\":\"{\\\"right\\\":0}\"}", want: "200|5/0", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"PATCH\",\"Body\":\"{}\"}", want: "200|5/5", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"PATCH\",\"Body\":\"[]\"}", want: "400|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"PATCH\",\"Body\":\"{\\\"left\\\":true}\"}", want: "400|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\"}", want: "405|", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := PanChannel(c.input)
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
