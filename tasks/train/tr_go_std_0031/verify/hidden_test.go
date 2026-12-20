package main

import (
	"testing"
)

func TestExternalThemeCookie(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"light\",\"Inspect\":[\"Set-Cookie\"]}", want: "204|tone=light; Path=/notes; Max-Age=86400; SameSite=Lax|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"DELETE\",\"Inspect\":[\"Set-Cookie\"]}", want: "405||", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"DARK\"}", want: "422|", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ThemeCookie(c.input)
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
