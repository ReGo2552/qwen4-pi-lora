package main

import (
	"testing"
)

func TestExternalCabinetHelp(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"d/brush/index.txt\":\"tip\",\"d/index.txt\":\"all\"},\"At\":\"d\",\"Key\":\"brush\"}", want: "tip", bad: false},
		{input: "{\"Files\":{\"index.txt\":\"home\"},\"At\":\".\",\"Key\":\"missing\"}", want: "home", bad: false},
		{input: "{\"Files\":{},\"At\":\"d\",\"Key\":\"x\"}", want: "", bad: true},
		{input: "{\"Files\":{\"doc/index.txt\":\"v\"},\"At\":\"doc\",\"Key\":\"../x\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CabinetHelp(c.input)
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
