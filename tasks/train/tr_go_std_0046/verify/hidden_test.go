package main

import (
	"testing"
)

func TestExternalClipTranscript(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"s.a/one.vtt\":\"OK\"},\"At\":\"s.a/one.wav\",\"Key\":\"\"}", want: "OK", bad: false},
		{input: "{\"Files\":{\"x.a.b.vtt\":\"a\\nb\"},\"At\":\"x.a.b.wav\",\"Key\":\"\"}", want: "a\nb", bad: false},
		{input: "{\"Files\":{\"clip.vtt\":\"\"},\"At\":\"clip.mp3\",\"Key\":\"\"}", want: "", bad: false},
		{input: "{\"Files\":{},\"At\":\"../bad.wav\",\"Key\":\"\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ClipTranscript(c.input)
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
