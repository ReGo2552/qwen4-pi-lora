package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutWriteRecipients(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"aliases", "From: w@example.org\r\nTo: \"May, T\" <May@Example.org>, ink@test.org\r\nTo: JO@sample.org\r\nCc: may@example.ORG,\r\n ink@TEST.ORG, t@example.org\r\n\r\nCc: ignored@x.org", "May@Example.org\nink@test.org\nJO@sample.org\nt@example.org\n", false},
		{"empty", "From: a@b.test\n\nbody", "", false},
		{"invalid", "To: good@x.org\nCc: <incomplete\n\nbody", "", true}} {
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
func TestHoldoutNoPartialMail(t *testing.T) {
	var w bytes.Buffer
	e := WriteRecipients(strings.NewReader("To: valid@post.test\nCc: <unfinished\n\nletter"), &w)
	if e == nil || w.Len() != 0 {
		t.Errorf("partial mail rows: %q %v", w.String(), e)
	}
}
