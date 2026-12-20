package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutRollUpGroups(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"forest", "[{\"id\":\"leaf\",\"parent\":\"sub\",\"count\":5},{\"id\":\"other\",\"count\":2},{\"id\":\"root\",\"count\":1},{\"id\":\"sub\",\"parent\":\"root\",\"count\":9}]", "leaf\t5\nother\t2\nroot\t15\nsub\t14\n", false},
		{"disconnected cycle", "[{\"id\":\"s\"},{\"id\":\"x\",\"parent\":\"y\"},{\"id\":\"y\",\"parent\":\"x\"}]", "", true},
		{"dangling", "[{\"id\":\"s\",\"parent\":\"x\"}]", "", true},
		{"duplicate", "[{\"id\":\"a\"},{\"id\":\"a\"}]", "", true},
		{"empty", "[]", "", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := RollUpGroups(strings.NewReader(tc.input), &got)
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
