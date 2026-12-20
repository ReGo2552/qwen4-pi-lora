package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalHexTape(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "00\tfE\n# more\nAb", want: "00FEAB", bad: false},
		{input: "AB#note", want: "AB", bad: false},
		{input: "AB\u000bCD", want: "", bad: true},
		{input: "0000", want: "", bad: true},
		{input: "g0", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := HexTape(c.input)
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
type stopHexTapeWriter struct{}

func (stopHexTapeWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularHexTapeIO(t *testing.T) {
	data := []byte{48, 48, 9, 102, 69, 10, 35, 32, 109, 111, 114, 101, 10, 65, 98}
	var err error
	var out bytes.Buffer
	err = ConvertHexTape(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "00FEAB" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertHexTape(strings.NewReader(string(data)), stopHexTapeWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
