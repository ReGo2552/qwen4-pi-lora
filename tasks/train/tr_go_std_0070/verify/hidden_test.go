package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalVisibleInks(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "AAIA/gACAP8BAgAB", want: "2", bad: false},
		{input: "BQIAAAUCABM=", want: "1", bad: false},
		{input: "", want: "0", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := VisibleInks(c.input)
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
type stopVisibleInksWriter struct{}

func (stopVisibleInksWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularVisibleInksIO(t *testing.T) {
	data := []byte{0, 2, 0, 254, 0, 2, 0, 255, 1, 2, 0, 1}
	var err error
	var out bytes.Buffer
	err = ConvertVisibleInks(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "2" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertVisibleInks(strings.NewReader(string(data)), stopVisibleInksWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
