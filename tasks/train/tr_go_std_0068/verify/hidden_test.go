package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalCaptionUTF16(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "//5BADzYut9CAA==", want: "A🎺B", bad: false},
		{input: "/v8AQf7/AEM=", want: "A\ufeffC", bad: false},
		{input: "/v/cAA==", want: "", bad: true},
		{input: "//4A", want: "", bad: true},
		{input: "AGE=", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := CaptionUTF16(c.input)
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
type stopCaptionUTF16Writer struct{}

func (stopCaptionUTF16Writer) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularCaptionUTF16IO(t *testing.T) {
	data := []byte{255, 254, 65, 0, 60, 216, 186, 223, 66, 0}
	var err error
	var out bytes.Buffer
	err = ConvertCaptionUTF16(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "A🎺B" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertCaptionUTF16(strings.NewReader(string(data)), stopCaptionUTF16Writer{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
