package main

import (
	"testing"
)

func TestPublishedCaptureLabel(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Pattern\": \"(?P<w>[A-Z]+)-([0-9]+)\", \"Template\": \"${2}:$w\", \"Text\": \"AB-7 CD-8\"}", want: "7:AB", bad: false},
		{input: "{\"Pattern\": \"x\", \"Template\": \"ok\", \"Text\": \"box\"}", want: "ok", bad: false},
		{input: "{\"Pattern\": \"[\", \"Text\": \"x\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CaptureLabel(c.input)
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
