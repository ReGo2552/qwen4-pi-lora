package main

import (
	"testing"
)

func TestExternalExecutablePapers(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"book\":\"100 first paper\\n011 no\\n744 last\",\"first paper\":\"\",\"no\":\"\",\"last\":\"\"},\"At\":\"book\",\"Key\":\"\"}", want: "first paper\nlast", bad: false},
		{input: "{\"Files\":{\"r\":\"000 a\",\"a\":\"\"},\"At\":\"r\",\"Key\":\"\"}", want: "", bad: false},
		{input: "{\"Files\":{\"r\":\"100 missing\"},\"At\":\"r\",\"Key\":\"\"}", want: "", bad: true},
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
