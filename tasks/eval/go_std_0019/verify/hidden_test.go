package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutPatchPreferences(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"nested", "{\"win\":{\"w\":13,\"h\":99,\"pins\":[1]}} {\"win\":{\"w\":14,\"pins\":null}}", "{\"win\":{\"h\":99,\"w\":14}}\n", false},
		{"object on nil", "14 {\"p\":{\"keep\":9007199254740993,\"gone\":null}}", "{\"p\":{\"keep\":9007199254740993}}\n", false},
		{"array", "{\"a\":2} [1,null]", "[1,null]\n", false},
		{"root null", "[1] null", "null\n", false},
		{"extra", "{} {} {}", "", true}} {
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
