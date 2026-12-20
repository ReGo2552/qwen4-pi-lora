package main

import (
	"testing"
)

func TestPublishedDraftDownload(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Path\":\"/draft?name=rough+copy.txt\",\"Inspect\":[\"Content-Disposition\"]}", want: "200|attachment; filename=\"rough copy.txt\"|draft", bad: false},
		{input: "{\"Path\":\"/draft?name=note.txt\",\"Inspect\":[\"Content-Disposition\"]}", want: "200|attachment; filename=note.txt|draft", bad: false},
		{input: "{\"Path\":\"/draft?name=\"}", want: "400|", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := DraftDownload(c.input)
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
