package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalExportedMethods(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "package p; type Drum int;func(*Drum) Beat(){};func(Drum) soft(){};func(Drum) Mix(){}", want: "Beat,Mix", bad: false},
		{input: "package p;type I interface{ Run() };func Run(){}", want: "", bad: false},
		{input: "package p;func(", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ExportedMethods(c.input)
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
type stopExportedMethodsWriter struct{}

func (stopExportedMethodsWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularExportedMethodsIO(t *testing.T) {
	data := []byte{112, 97, 99, 107, 97, 103, 101, 32, 112, 59, 32, 116, 121, 112, 101, 32, 68, 114, 117, 109, 32, 105, 110, 116, 59, 102, 117, 110, 99, 40, 42, 68, 114, 117, 109, 41, 32, 66, 101, 97, 116, 40, 41, 123, 125, 59, 102, 117, 110, 99, 40, 68, 114, 117, 109, 41, 32, 115, 111, 102, 116, 40, 41, 123, 125, 59, 102, 117, 110, 99, 40, 68, 114, 117, 109, 41, 32, 77, 105, 120, 40, 41, 123, 125}
	var err error
	var out bytes.Buffer
	err = ConvertExportedMethods(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "Beat,Mix" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertExportedMethods(strings.NewReader(string(data)), stopExportedMethodsWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
