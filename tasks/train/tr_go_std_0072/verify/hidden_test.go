package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalSeparatedSheet(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "[[\"a,b\", \"two\\nlines\"], [\"\", \"q\"]]", want: "a,b;\"two\nlines\"\n;q\n", bad: false},
		{input: "[[\" name\", \"ok\"]]", want: "\" name\";ok\n", bad: false},
		{input: "[5]", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := SeparatedSheet(c.input)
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
type stopSeparatedSheetWriter struct{}

func (stopSeparatedSheetWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularSeparatedSheetIO(t *testing.T) {
	data := []byte{91, 91, 34, 97, 44, 98, 34, 44, 32, 34, 116, 119, 111, 92, 110, 108, 105, 110, 101, 115, 34, 93, 44, 32, 91, 34, 34, 44, 32, 34, 113, 34, 93, 93}
	var err error
	var out bytes.Buffer
	err = ConvertSeparatedSheet(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "a,b;\"two\nlines\"\n;q\n" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertSeparatedSheet(strings.NewReader(string(data)), stopSeparatedSheetWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
