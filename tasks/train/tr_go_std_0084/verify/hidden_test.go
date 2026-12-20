package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalCoveredStatements(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "mode: atomic\nsrc:1 2 8\nsrc:2 1 1\nsrc:3 0 42", want: "3/3", bad: false},
		{input: "mode: set\nsrc:1 10 0", want: "0/10", bad: false},
		{input: "mode: set\nsrc:1 -2 1", want: "", bad: true},
		{input: "mode: set\nbad", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CoveredStatements(c.input)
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
type stopCoveredStatementsWriter struct{}

func (stopCoveredStatementsWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularCoveredStatementsIO(t *testing.T) {
	data := []byte{109, 111, 100, 101, 58, 32, 97, 116, 111, 109, 105, 99, 10, 115, 114, 99, 58, 49, 32, 50, 32, 56, 10, 115, 114, 99, 58, 50, 32, 49, 32, 49, 10, 115, 114, 99, 58, 51, 32, 48, 32, 52, 50}
	var err error
	var out bytes.Buffer
	err = ConvertCoveredStatements(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "3/3" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertCoveredStatements(strings.NewReader(string(data)), stopCoveredStatementsWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
