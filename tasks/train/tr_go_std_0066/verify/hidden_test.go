package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalFiniteMin(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "AABgQAAAwH8AAKC/", want: "2:-1.25", bad: false},
		{input: "AADAPwAAAEA=", want: "2:1.5", bad: false},
		{input: "AACAfw==", want: "", bad: true},
		{input: "", want: "0:-", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := FiniteMin(c.input)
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
type stopFiniteMinWriter struct{}

func (stopFiniteMinWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularFiniteMinIO(t *testing.T) {
	data := []byte{0, 0, 96, 64, 0, 0, 192, 127, 0, 0, 160, 191}
	var err error
	var out bytes.Buffer
	err = ConvertFiniteMin(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "2:-1.25" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertFiniteMin(strings.NewReader(string(data)), stopFiniteMinWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
