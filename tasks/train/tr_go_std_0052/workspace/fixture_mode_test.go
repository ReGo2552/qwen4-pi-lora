package main

import (
	"testing"
)

func TestPublishedExecutablePapers(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"r\":\"700 run\\n010 skip\",\"run\":\"x\",\"skip\":\"x\"},\"At\":\"r\",\"Key\":\"\"}", want: "run", bad: false},
		{input: "{\"Files\":{\"r\":\"999 z\",\"z\":\"\"},\"At\":\"r\",\"Key\":\"\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ExecutablePapers(c.input)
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
