package main

import (
	"bytes"
	"strings"
	"testing"
	"testing/iotest"
)

func TestHoldoutDecodeFrames(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		bad               bool
	}{{"cut header", "\u0000", "", true},
		{"cut body", "\u0000\u0003ab", "", true},
		{"too large", "\u0010\u0001", "", true},
		{"full final", "\u0000\u0002AB\u0000\u0000", "4142\n\n", false}} {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			err := DecodeFrames(strings.NewReader(tc.input), &got)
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
func TestHoldoutFragmented(t *testing.T) {
	var dst bytes.Buffer
	err := DecodeFrames(iotest.OneByteReader(strings.NewReader("\x00\x04abcd\x00\x02ef")), &dst)
	if err != nil || dst.String() != "61626364\n6566\n" {
		t.Fatalf("fragmented source: output=%q error=%v", dst.String(), err)
	}
	dst.Reset()
	err = DecodeFrames(strings.NewReader("\x10\x00"+strings.Repeat("x", 4096)+"\x00"), &dst)
	if err == nil || dst.String() != strings.Repeat("78", 4096)+"\n" {
		t.Errorf("limit/incomplete final frame: bytes=%d error=%v", dst.Len(), err)
	}
}
