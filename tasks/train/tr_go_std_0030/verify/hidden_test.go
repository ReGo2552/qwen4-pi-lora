package main

import (
	"testing"
)

func TestExternalRouteOptions(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/missing\",\"Method\":\"OPTIONS\",\"Inspect\":[\"Allow\"]}", want: "404||", bad: false},
		{input: "{\"Path\":\"/mix\",\"Method\":\"OPTIONS\",\"Inspect\":[\"Allow\"]}", want: "204|GET, POST, OPTIONS|", bad: false},
		{input: "{\"Path\":\"/mix\",\"Method\":\"DELETE\",\"Inspect\":[\"Allow\"]}", want: "405|GET, POST, OPTIONS|", bad: false},
		{input: "{\"Path\":\"/ink\"}", want: "200|ink", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := RouteOptions(c.input)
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
