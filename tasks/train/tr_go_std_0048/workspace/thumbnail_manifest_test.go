package main

import (
	"testing"
)

func TestPublishedThumbPointer(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"v/current\":\" swatch \\r\\n\",\"v/ swatch \":\"blue\"},\"At\":\"v/current\",\"Key\":\"\"}", want: "blue", bad: false},
		{input: "{\"Files\":{\"current\":\"ink\",\"ink\":\"ok\"},\"At\":\"current\",\"Key\":\"\"}", want: "ok", bad: false},
		{input: "{\"Files\":{\"current\":\"x\\ny\"},\"At\":\"current\",\"Key\":\"\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ThumbPointer(c.input)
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
