package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutExportTitles(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"folded value", "BEGIN:VEVENT\r\nSUMMARY:Confe\r\n rence\r\n\t  42\r\nEND:VEVENT", "Conference  42\n", false},
		{"folded property", "BEGIN:VEVENT\nSUM\n MARY:day\nEND:VEVENT\n", "day\n", false},
		{"orphan", " x\n", "", true},
		{"last field", "SUMMARY:x\nBEGIN:VEVENT\nSUMMARY:a\nSUMMARY:\nEND:VEVENT\n", "\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := ExportTitles(strings.NewReader(tc.input), &got)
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
