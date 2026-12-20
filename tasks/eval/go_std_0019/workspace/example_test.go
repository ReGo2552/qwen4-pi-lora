package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesPatchPreferences(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"flat", "{\"theme\":\"blue\",\"size\":2} {\"size\":null,\"lang\":\"ru\"}", "{\"lang\":\"ru\",\"theme\":\"blue\"}\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := PatchPreferences(strings.NewReader(tc.input), &got)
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
