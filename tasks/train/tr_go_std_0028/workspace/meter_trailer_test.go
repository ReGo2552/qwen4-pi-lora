package main

import (
	"testing"
)

func TestPublishedMeterRows(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" x \\n\\n y\",\"Inspect\":[\"X-Rows\"],\"Trailers\":[\"X-Rows\"]}", want: "200||2|x\ny\n", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Trailers\":[\"X-Rows\"]}", want: "200|0|", bad: false},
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
