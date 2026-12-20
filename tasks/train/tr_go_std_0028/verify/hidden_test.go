package main

import (
	"testing"
)

func TestExternalMeterRows(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"  \\r\\n й \\r\\n\",\"Trailers\":[\"X-Rows\"]}", want: "200|1|й\n", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"PUT\",\"Trailers\":[\"X-Rows\"]}", want: "405||", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"alone\",\"Inspect\":[\"Trailer\"],\"Trailers\":[\"X-Rows\"]}", want: "200|X-Rows|1|alone\n", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := MeterRows(c.input)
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
