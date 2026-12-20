package main

import (
	"testing"
)

func TestExternalMappedPosition(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"p.go\":\"package p\\n//line guide:70\\nvar Beam int\"},\"At\":\"p.go\",\"Key\":\"Beam\"}", want: "70:0", bad: false},
		{input: "{\"Files\":{\"a.go\":\"package a\\nconst text = \\\"Ghost\\\"\\n// Ghost\"},\"At\":\"a.go\",\"Key\":\"Ghost\"}", want: "", bad: true},
		{input: "{\"Files\":{\"x\":\"??\"},\"At\":\"x\",\"Key\":\"q\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := MappedPosition(c.input)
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
