package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalSeparatedSizes(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "é\n\u001ek", want: "3,1", bad: false},
		{input: "\u001e", want: "0", bad: false},
		{input: "abcd", want: "4", bad: false},
		{input: "\u001e\u001eя", want: "0,0,2", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SeparatedSizes(c.input)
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
type stopSeparatedSizesWriter struct{}

func (stopSeparatedSizesWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularSeparatedSizesIO(t *testing.T) {
	data := []byte{195, 169, 10, 30, 107}
	var err error
	var out bytes.Buffer
	err = ConvertSeparatedSizes(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "3,1" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertSeparatedSizes(strings.NewReader(string(data)), stopSeparatedSizesWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
