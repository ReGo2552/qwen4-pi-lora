package main

import (
	"testing"
)

func TestExternalMirrorBuild(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"src.go\":\"// note\\n//go:build hall || (paper && ink)\\n\\npackage p\"},\"At\":\"src.go\",\"Key\":\"paper,ink\"}", want: "included", bad: false},
		{input: "{\"Files\":{\"b\":\"//go:build red\\n//go:build blue\\npackage p\"},\"At\":\"b\",\"Key\":\"red\"}", want: "", bad: true},
		{input: "{\"Files\":{\"b\":\"//go:build red &&\\npackage p\"},\"At\":\"b\",\"Key\":\"red\"}", want: "", bad: true},
		{input: "{\"Files\":{\"body.go\":\"package p\\n//go:build other\"},\"At\":\"body.go\",\"Key\":\"\"}", want: "included", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := MirrorBuild(c.input)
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
