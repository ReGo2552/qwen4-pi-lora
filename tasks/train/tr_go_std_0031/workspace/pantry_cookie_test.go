package main

import (
	"testing"
)

func TestPublishedThemeCookie(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\" dark \",\"Inspect\":[\"Set-Cookie\"]}", want: "204|tone=dark; Path=/notes; Max-Age=86400; SameSite=Lax|", bad: false},
		{input: "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"unknown\",\"Inspect\":[\"Set-Cookie\"]}", want: "422||", bad: false},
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
