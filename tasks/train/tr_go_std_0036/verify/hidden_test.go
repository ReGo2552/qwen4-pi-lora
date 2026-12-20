package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalSpoolHex(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "rr", want: "ff", bad: false},
		{input: "87cURD]o", want: "48656c6c6f21", bad: false},
		{input: "z \n z", want: "0000000000000000", bad: false},
		{input: "!", want: "", bad: true},
		{input: "za~", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SpoolHex(c.input)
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
type stopSpoolHexWriter struct{}

func (stopSpoolHexWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularSpoolHexIO(t *testing.T) {
	data := []byte{114, 114}
	var err error
	var out bytes.Buffer
	err = ConvertSpoolHex(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "ff" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertSpoolHex(strings.NewReader(string(data)), stopSpoolHexWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
