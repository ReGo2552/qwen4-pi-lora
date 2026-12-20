package main

import (
	"testing"
)

func TestExternalTailRows(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"f\":\"one\\r\\n\\r\\n\"},\"At\":\"f\",\"Key\":\"1\"}", want: "\r\n", bad: false},
		{input: "{\"Files\":{\"f\":\"one\"},\"At\":\"f\",\"Key\":\"4\"}", want: "one", bad: false},
		{input: "{\"Files\":{\"r\":\"z\"},\"At\":\"r\",\"Key\":\"0\"}", want: "", bad: true},
		{input: "{\"Files\":{},\"At\":\"missing\",\"Key\":\"2\"}", want: "", bad: true},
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
