package main

import (
	"testing"
)

func TestPublishedContentsPage(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"vol/all\":\"b\\na\",\"vol/b\":\"Bee\",\"vol/a\":\"A\"},\"At\":\"vol/all\",\"Key\":\"\"}", want: "Bee\nA", bad: false},
		{input: "{\"Files\":{\"all\":\"x\\nx\",\"x\":\"Hi\"},\"At\":\"all\",\"Key\":\"\"}", want: "Hi\nHi", bad: false},
		{input: "{\"Files\":{\"a\":\"no\"},\"At\":\"a\",\"Key\":\"\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ContentsPage(c.input)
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
