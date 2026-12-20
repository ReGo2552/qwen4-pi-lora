package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalPlotKeys(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"outer\":{\"x\":1,\"x\":2},\"number\":3}", want: "number,outer", bad: false},
		{input: "{\"a\":1,\"\\u0061\":2}", want: "", bad: true},
		{input: "{} {}", want: "", bad: true},
		{input: "[]", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := PlotKeys(c.input)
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
type stopPlotKeysWriter struct{}

func (stopPlotKeysWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularPlotKeysIO(t *testing.T) {
	data := []byte{123, 34, 111, 117, 116, 101, 114, 34, 58, 123, 34, 120, 34, 58, 49, 44, 34, 120, 34, 58, 50, 125, 44, 34, 110, 117, 109, 98, 101, 114, 34, 58, 51, 125}
	var err error
	var out bytes.Buffer
	err = ConvertPlotKeys(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "number,outer" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertPlotKeys(strings.NewReader(string(data)), stopPlotKeysWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
