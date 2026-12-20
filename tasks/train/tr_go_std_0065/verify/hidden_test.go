package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalSwatchOver(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"fg\":[255,0,0,128],\"bg\":[0,0,255]}", want: "#80007f", bad: false},
		{input: "{\"bg\":[1,2,3],\"fg\":[0,0,0,0]}", want: "#010203", bad: false},
		{input: "{\"fg\":[1,2,3,-1],\"bg\":[0,0,0]}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SwatchOver(c.input)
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
type stopSwatchOverWriter struct{}

func (stopSwatchOverWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularSwatchOverIO(t *testing.T) {
	data := []byte{123, 34, 102, 103, 34, 58, 91, 50, 53, 53, 44, 48, 44, 48, 44, 49, 50, 56, 93, 44, 34, 98, 103, 34, 58, 91, 48, 44, 48, 44, 50, 53, 53, 93, 125}
	var err error
	var out bytes.Buffer
	err = ConvertSwatchOver(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "#80007f" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertSwatchOver(strings.NewReader(string(data)), stopSwatchOverWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
