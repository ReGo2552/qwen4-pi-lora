package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutResolveProfiles(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"override after default declared late", "[poster]\nsize=A2\nink=\n[default]\nink=black\nsize=A4\n[book]\n# blank settings\n", "book.ink=black\nbook.size=A4\nposter.ink=\nposter.size=A2\n", false},
		{"section merge", "[ x ]\n a = 1=2 \n[x]\na=3=4\n", "x.a=3=4\n", false},
		{"bad section", "[one[2]\na=b\n", "", true},
		{"bad key", "[x]\n =4\n", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := ResolveProfiles(strings.NewReader(tc.input), &got)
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
