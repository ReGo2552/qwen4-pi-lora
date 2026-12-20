package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHoldoutWriteInventory(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"alternate order", "delta,note,item\n4,hello, mug\n-4,bye,mug\n2,,\"clip, red\"\n", "\"clip, red\",2\nmug,0\n", false},
		{"mixed", "x,item,delta\na,z, 6 \na,a,4\n", "a,4\nz,6\n", false},
		{"missing", "item,units\n", "", true},
		{"duplicate", "item,delta,delta\n", "", true},
		{"name", "delta,item\n3,  \n", "", true},
		{"bad int", "item,delta\nx,five\n", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := WriteInventory(strings.NewReader(tc.input), &got)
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
