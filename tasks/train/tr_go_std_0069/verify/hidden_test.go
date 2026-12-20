package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalCaptureLabel(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "{\"Pattern\": \"(oak)?(ash)\", \"Template\": \"$$${2}/${1}\", \"Text\": \"ash\"}", want: "$ash/", bad: false},
		{input: "{\"Pattern\": \"([a-z]+)\", \"Template\": \"${1}_tag\", \"Text\": \"red blue\"}", want: "red_tag", bad: false},
		{input: "{\"Pattern\": \"[0-9]+\", \"Text\": \"blue\"}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CaptureLabel(c.input)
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
type stopCaptureLabelWriter struct{}

func (stopCaptureLabelWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularCaptureLabelIO(t *testing.T) {
	data := []byte{123, 34, 80, 97, 116, 116, 101, 114, 110, 34, 58, 32, 34, 40, 111, 97, 107, 41, 63, 40, 97, 115, 104, 41, 34, 44, 32, 34, 84, 101, 109, 112, 108, 97, 116, 101, 34, 58, 32, 34, 36, 36, 36, 123, 50, 125, 47, 36, 123, 49, 125, 34, 44, 32, 34, 84, 101, 120, 116, 34, 58, 32, 34, 97, 115, 104, 34, 125}
	var err error
	var out bytes.Buffer
	err = ConvertCaptureLabel(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "$ash/" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertCaptureLabel(strings.NewReader(string(data)), stopCaptureLabelWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
