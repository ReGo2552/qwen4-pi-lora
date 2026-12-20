package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalLabelLZW(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "gBQJ5TKhFKUB", want: "POSTER", bad: false},
		{input: "gBBIRCIMBA==", want: "ABBA", bad: false},
		{input: "", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LabelLZW(c.input)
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
type stopLabelLZWWriter struct{}

func (stopLabelLZWWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularLabelLZWIO(t *testing.T) {
	data := []byte{128, 20, 9, 229, 50, 161, 20, 165, 1}
	var err error
	var out bytes.Buffer
	err = ConvertLabelLZW(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "POSTER" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertLabelLZW(strings.NewReader(string(data)), stopLabelLZWWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
