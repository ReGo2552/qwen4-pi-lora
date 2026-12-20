package main

import (
	"testing"
)

func TestPublishedRouteOptions(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/ink\",\"Method\":\"OPTIONS\",\"Inspect\":[\"Allow\"]}", want: "204|GET, OPTIONS|", bad: false},
		{input: "{\"Path\":\"/mix\",\"Method\":\"POST\"}", want: "200|mix", bad: false},
		{input: "{\"Path\":\"/ink\",\"Method\":\"POST\",\"Inspect\":[\"Allow\"]}", want: "405|GET, OPTIONS|", bad: false},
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
