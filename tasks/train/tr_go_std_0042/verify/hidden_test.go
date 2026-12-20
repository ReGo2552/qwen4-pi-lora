package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalSignedMeter(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "gAF/Aw==", want: "64;-64;-2", bad: false},
		{input: "AYA=", want: "", bad: true},
		{input: "////////////////", want: "", bad: true},
		{input: "not base64", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SignedMeter(c.input)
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
type stopSignedMeterWriter struct{}

func (stopSignedMeterWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularSignedMeterIO(t *testing.T) {
	data := []byte{128, 1, 127, 3}
	var err error
	var out bytes.Buffer
	err = ConvertSignedMeter(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "64;-64;-2" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertSignedMeter(strings.NewReader(string(data)), stopSignedMeterWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
