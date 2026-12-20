package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutExportIDs(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"larger than double", "[{\"id\":9007199254740993},{\"id\":123456789012345678901234567891}]", "9007199254740993\n123456789012345678901234567891\n", false},
		{"preserve spelling", "[{\"note\":\"ok\",\"id\":\"00100\"},{\"id\":0}]", "00100\n0\n", false},
		{"negative", "[{\"id\":-3}]", "", true},
		{"decimal", "[{\"id\":2.5}]", "", true},
		{"exponent", "[{\"id\":1e2}]", "", true},
		{"missing", "[{\"ID\":2}]", "", true},
		{"trailing", "[] {}", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := ExportIDs(strings.NewReader(tc.input), &got)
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
