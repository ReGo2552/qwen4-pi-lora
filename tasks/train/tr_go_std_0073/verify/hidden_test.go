package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalSnapOffsets(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "40ms\n-19ms\n-20ms\n61ms", want: "0s\n-40ms\n80ms", bad: false},
		{input: "1m\n90s", want: "2m0s", bad: false},
		{input: "wrong", want: "", bad: true},
		{input: "1s\nx", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SnapOffsets(c.input)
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
type stopSnapOffsetsWriter struct{}

func (stopSnapOffsetsWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularSnapOffsetsIO(t *testing.T) {
	data := []byte{52, 48, 109, 115, 10, 45, 49, 57, 109, 115, 10, 45, 50, 48, 109, 115, 10, 54, 49, 109, 115}
	var err error
	var out bytes.Buffer
	err = ConvertSnapOffsets(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "0s\n-40ms\n80ms" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertSnapOffsets(strings.NewReader(string(data)), stopSnapOffsetsWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
