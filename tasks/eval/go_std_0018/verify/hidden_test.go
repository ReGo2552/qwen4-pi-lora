package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutWriteSheet(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"wider later", "a\nb,\"m,n\",o\nc,d\n", "a,b,c\n,\"m,n\",d\n,o,\n", false},
		{"empty", "", "", false},
		{"short later", "k,v\nsolo\n", "k,solo\nv,\n", false},
		{"quote error", "a,b\n\"unfinished", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WriteSheet(strings.NewReader(tc.input), &got)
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
func TestHoldoutNoPartialSheet(t *testing.T) {
	var w bytes.Buffer
	e := WriteSheet(strings.NewReader("x,y\na,b\n\"unfinished"), &w)
	if e == nil || w.Len() != 0 {
		t.Errorf("partial sheet: %q %v", w.String(), e)
	}
}
