package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalRecordOffsets(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "\nза,1\r\nu,v", want: "9,12", bad: false},
		{input: "\"a,b\",x\nlast", want: "8,12", bad: false},
		{input: "\n\n", want: "", bad: false},
		{input: "x,\"no", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := RecordOffsets(c.input)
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
type stopRecordOffsetsWriter struct{}

func (stopRecordOffsetsWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularRecordOffsetsIO(t *testing.T) {
	data := []byte{10, 208, 183, 208, 176, 44, 49, 13, 10, 117, 44, 118}
	var err error
	var out bytes.Buffer
	err = ConvertRecordOffsets(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "9,12" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertRecordOffsets(strings.NewReader(string(data)), stopRecordOffsetsWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
