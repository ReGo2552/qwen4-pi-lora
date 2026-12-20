package main

import (
	"testing"
)

func TestPublishedTailRows(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"r\":\"a\\nb\\n\"},\"At\":\"r\",\"Key\":\"1\"}", want: "b\n", bad: false},
		{input: "{\"Files\":{\"r\":\"x\\n\\ny\"},\"At\":\"r\",\"Key\":\"2\"}", want: "\ny", bad: false},
		{input: "{\"Files\":{\"z\":\"\"},\"At\":\"z\",\"Key\":\"1\"}", want: "", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := TailRows(c.input)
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
