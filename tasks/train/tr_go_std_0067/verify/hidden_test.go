package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalConsoleGob(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "KH8DAQEERGlhbAH/gAABAwEETmFtZQEMAAEBTgEEAAEDTGl0AQIAAAAO/4ABBWFscGhhAQEBAQAD/4AACv+AAQF6AQYBAQA=", want: "alpha:-1:on\n:0:off\nz:3:on", bad: false},
		{input: "KH8DAQEERGlhbAH/gAABAwEETmFtZQEMAAEBTgEEAAEDTGl0AQIAAAAD/4AA", want: ":0:off", bad: false},
		{input: "YnJva2Vu", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ConsoleGob(c.input)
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
type stopConsoleGobWriter struct{}

func (stopConsoleGobWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularConsoleGobIO(t *testing.T) {
	data := []byte{40, 127, 3, 1, 1, 4, 68, 105, 97, 108, 1, 255, 128, 0, 1, 3, 1, 4, 78, 97, 109, 101, 1, 12, 0, 1, 1, 78, 1, 4, 0, 1, 3, 76, 105, 116, 1, 2, 0, 0, 0, 14, 255, 128, 1, 5, 97, 108, 112, 104, 97, 1, 1, 1, 1, 0, 3, 255, 128, 0, 10, 255, 128, 1, 1, 122, 1, 6, 1, 1, 0}
	var err error
	var out bytes.Buffer
	err = ConvertConsoleGob(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "alpha:-1:on\n:0:off\nz:3:on" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertConsoleGob(strings.NewReader(string(data)), stopConsoleGobWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
