package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutSummarizeLedger(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"older after newer", "{\"id\":\"b\",\"rev\":3,\"status\":\"closed\"}\n{\"id\":\"b\",\"rev\":2,\"status\":\"open\"}\n{\"id\":\"a\",\"rev\":1,\"status\":\"open\"}\n", "a\n", false},
		{"equal revision", "{\"id\":\"a\",\"rev\":2,\"status\":\"closed\"}\n\n{\"id\":\"a\",\"rev\":2,\"status\":\"open\"}\n", "a\n", false},
		{"order", "{\"id\":\"z\",\"rev\":1,\"status\":\"open\"}\n{\"id\":\"q\",\"rev\":2,\"status\":\"open\"}\n", "q\nz\n", false},
		{"bad status", "{\"id\":\"q\",\"rev\":2,\"status\":\"none\"}\n", "", true},
		{"bad revision", "{\"id\":\"q\",\"rev\":0,\"status\":\"open\"}\n", "", true},
		{"not JSON", "bad\n", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := SummarizeLedger(strings.NewReader(tc.input), &got)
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
