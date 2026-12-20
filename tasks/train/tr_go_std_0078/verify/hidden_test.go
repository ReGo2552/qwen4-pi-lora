package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalTypeAliasIndex(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "package p;type(A=int; B string; c = []byte)", want: "A\nc", bad: false},
		{input: "package p;type Real struct{}", want: "", bad: false},
		{input: "package p;type A =", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := TypeAliasIndex(c.input)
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
type stopTypeAliasIndexWriter struct{}

func (stopTypeAliasIndexWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularTypeAliasIndexIO(t *testing.T) {
	data := []byte{112, 97, 99, 107, 97, 103, 101, 32, 112, 59, 116, 121, 112, 101, 40, 65, 61, 105, 110, 116, 59, 32, 66, 32, 115, 116, 114, 105, 110, 103, 59, 32, 99, 32, 61, 32, 91, 93, 98, 121, 116, 101, 41}
	var err error
	var out bytes.Buffer
	err = ConvertTypeAliasIndex(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "A\nc" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertTypeAliasIndex(strings.NewReader(string(data)), stopTypeAliasIndexWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
