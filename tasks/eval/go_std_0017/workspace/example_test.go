package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesWriteRecipients(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"plain", "From: pos@example.org\nTo: Lea <l@example.org>\nCc: a@sample.org\n\nmemo", "l@example.org\na@sample.org\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WriteRecipients(strings.NewReader(tc.input), &got)
			if tc.bad {
				if err == nil {
					t.Fatalf("expected invalid input, got %q", got.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.String() != tc.want {
				t.Errorf("got %q; want %q", got.String(), tc.want)
			}
		})
	}
}
