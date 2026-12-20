package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalLiteralBytes(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "\"\\u00e9\"\n\"\"", want: "2,0", bad: false},
		{input: "\"\\x00\"", want: "1", bad: false},
		{input: "\"x\" + \"y\"", want: "", bad: true},
		{input: "\"\\q\"", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LiteralBytes(c.input)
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
type stopLiteralBytesWriter struct{}

func (stopLiteralBytesWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularLiteralBytesIO(t *testing.T) {
	data := []byte{34, 92, 117, 48, 48, 101, 57, 34, 10, 34, 34}
	var err error
	var out bytes.Buffer
	err = ConvertLiteralBytes(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "2,0" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertLiteralBytes(strings.NewReader(string(data)), stopLiteralBytesWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
