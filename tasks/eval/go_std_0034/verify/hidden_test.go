package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutLocateValue(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"literal tilde one", "{\"doc\":{\"~1\":\"literal\",\"/\":\"slash\"},\"pointer\":\"/~01\"}", "\"literal\"\n", false},
		{"slash and empty", "{\"doc\":{\"a/b\":{\"\":9007199254740993}},\"pointer\":\"/a~1b/\"}", "9007199254740993\n", false},
		{"root null", "{\"doc\":null,\"pointer\":\"\"}", "null\n", false},
		{"bad escape", "{\"doc\":{\"~2\":2},\"pointer\":\"/~2\"}", "", true},
		{"array zero padded", "{\"doc\":[1,2],\"pointer\":\"/01\"}", "", true},
		{"missing doc", "{\"pointer\":\"\"}", "", true},
		{"numeric key", "{\"doc\":{\"01\":7},\"pointer\":\"/01\"}", "7\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := LocateValue(strings.NewReader(tc.input), &got)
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
