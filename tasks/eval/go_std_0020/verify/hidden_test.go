package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutWrapMarquee(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"runes", "5\n да  \nآب   ж\n\n\n終\n\n", "да آب\nж\n\n終\n", false},
		{"long unchanged", "2\nсимвол x\n", "символ\nx\n", false},
		{"empty", "12\n\n\n", "", false},
		{"width zero", "0\nabc", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WrapMarquee(strings.NewReader(tc.input), &got)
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
