package main

import (
	"testing"
)

func TestPublishedClipTranscript(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Files\":{\"takes/v2.low.flac\":\"\",\"takes/v2.low.vtt\":\"second\"},\"At\":\"takes/v2.low.flac\",\"Key\":\"\"}", want: "second", bad: false},
		{input: "{\"Files\":{\"s/a.vtt\":\"notes\"},\"At\":\"s/a\",\"Key\":\"\"}", want: "notes", bad: false},
		{input: "{\"Files\":{},\"At\":\"lost.ogg\",\"Key\":\"\"}", want: "", bad: true},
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
