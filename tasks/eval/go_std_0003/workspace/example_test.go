package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExamplesExportTitles(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"ordinary", "BEGIN:VEVENT\nSUMMARY:Lunch\nEND:VEVENT\n", "Lunch\n", false},
		{"no summary", "BEGIN:VEVENT\nLOCATION:Lab\nEND:VEVENT\n", "", false}} {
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
