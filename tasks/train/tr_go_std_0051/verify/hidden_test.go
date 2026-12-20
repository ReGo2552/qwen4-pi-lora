package main

import (
	"testing"
)

func TestExternalChangedTiles(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"old/z\":\"aa\",\"new/z\":\"bb\",\"old/a\":\"x\",\"new/a\":\"xy\",\"old/deep/z\":\"yes\",\"new/deep/z\":\"no\"},\"At\":\"old\",\"Key\":\"new\"}", want: "a\nz", bad: false},
		{input: "{\"Files\":{\"o/e\":\"\",\"n/e\":\"\"},\"At\":\"o\",\"Key\":\"n\"}", want: "", bad: false},
		{input: "{\"Files\":{\"o/x\":\"r\"},\"At\":\"o\",\"Key\":\"n\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ChangedTiles(c.input)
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
