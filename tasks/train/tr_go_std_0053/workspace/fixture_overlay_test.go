package main

import (
	"testing"
)

func TestPublishedFirstCaption(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"set\":\"[\\\"a\\\",\\\"b\\\"]\",\"p/a\":\"\ufeffA\ufeffB\\nend\",\"p/b\":\" Z \\r\\nnext\"},\"At\":\"set\",\"Key\":\"p\"}", want: "A\ufeffB| Z ", bad: false},
		{input: "{\"Files\":{\"s\":\"[]\"},\"At\":\"s\",\"Key\":\"x\"}", want: "", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := FirstCaption(c.input)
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
