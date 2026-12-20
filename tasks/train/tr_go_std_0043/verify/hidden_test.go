package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalSwatchInflate(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "eLtYOhAeg/AgCmBiAFL2B+Q=", want: "ivory linen graphite", bad: false},
		{input: "eLtELQdIKy4pTcnMBwAJPQKZ", want: "", bad: true},
		{input: "eJxLLi0BAAKK", want: "", bad: true},
		{input: "eJy7OBEAAjUBYw==", want: "ё", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SwatchInflate(c.input)
			if c.bad {
				if err == nil {
					t.Fatalf("input %q: expected error, got %q", c.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("input %q: %v", c.input, err)
			}
			if got != c.want {
				t.Errorf("input %q: got %q, want %q", c.input, got, c.want)
			}
		})
	}
}

// STREAM
type stopSwatchInflateWriter struct{}

func (stopSwatchInflateWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularSwatchInflateIO(t *testing.T) {
	data := []byte{120, 187, 88, 58, 16, 30, 131, 240, 32, 10, 96, 98, 0, 82, 246, 7, 228}
	var err error
	var out bytes.Buffer
	err = ConvertSwatchInflate(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "ivory linen graphite" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertSwatchInflate(strings.NewReader(string(data)), stopSwatchInflateWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
