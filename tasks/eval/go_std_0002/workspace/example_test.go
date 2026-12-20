package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesSummarizeLedger(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"single", "{\"id\":\"a\",\"rev\":1,\"status\":\"open\"}\n", "a\n", false},
		{"empty", "\n\n", "", false}} {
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
