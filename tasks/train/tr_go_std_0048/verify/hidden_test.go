package main

import (
	"testing"
)

func TestExternalThumbPointer(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"box/which\":\"a \\n\",\"box/a \":\"space\"},\"At\":\"box/which\",\"Key\":\"\"}", want: "space", bad: false},
		{input: "{\"Files\":{\"which\":\"tile\\n\\n\",\"tile\":\"x\"},\"At\":\"which\",\"Key\":\"\"}", want: "", bad: true},
		{input: "{\"Files\":{\"which\":\"b/c\",\"b/c\":\"x\"},\"At\":\"which\",\"Key\":\"\"}", want: "", bad: true},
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
