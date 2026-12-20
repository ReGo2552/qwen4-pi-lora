package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalLegendTokens(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "// header\nж = \"a\\tb\"", want: "ID:ж\nEQ\nSTR:\"a\\tb\"", bad: false},
		{input: "a= `two  words` /*x*/ b", want: "ID:a\nEQ\nSTR:\"two  words\"\nID:b", bad: false},
		{input: "x= /*", want: "", bad: true},
		{input: "x=12", want: "", bad: true},
		{input: " // done", want: "", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := LegendTokens(c.input)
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
type stopLegendTokensWriter struct{}

func (stopLegendTokensWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularLegendTokensIO(t *testing.T) {
	data := []byte{47, 47, 32, 104, 101, 97, 100, 101, 114, 10, 208, 182, 32, 61, 32, 34, 97, 92, 116, 98, 34}
	var err error
	var out bytes.Buffer
	err = ConvertLegendTokens(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "ID:ж\nEQ\nSTR:\"a\\tb\"" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertLegendTokens(strings.NewReader(string(data)), stopLegendTokensWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
