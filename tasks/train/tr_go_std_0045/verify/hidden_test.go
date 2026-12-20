package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalProofBlock(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "...deep\nend\n.\nignore", want: "..deep\nend\n", bad: false},
		{input: "..\n.\n", want: ".\n", bad: false},
		{input: "unterminated", want: "", bad: true},
		{input: ".\nignored", want: "", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ProofBlock(c.input)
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
type stopProofBlockWriter struct{}

func (stopProofBlockWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularProofBlockIO(t *testing.T) {
	data := []byte{46, 46, 46, 100, 101, 101, 112, 10, 101, 110, 100, 10, 46, 10, 105, 103, 110, 111, 114, 101}
	var err error
	var out bytes.Buffer
	err = ConvertProofBlock(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "..deep\nend\n" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertProofBlock(strings.NewReader(string(data)), stopProofBlockWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
