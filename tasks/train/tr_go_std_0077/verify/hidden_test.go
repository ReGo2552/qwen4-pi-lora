package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalProofParts(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "[{\"Name\":\"s\",\"Text\":\"one\"},{\"Name\":\"s\",\"Text\":\"two\"},{\"Name\":\"scan\",\"Filename\":\"é.txt\",\"Text\":\"OK\"}]", want: "[[\"s\",\"\",\"one\"],[\"s\",\"\",\"two\"],[\"scan\",\"é.txt\",\"OK\"]]", bad: false},
		{input: "[{\"Name\":\"tone\",\"Text\":\"\"}]", want: "[[\"tone\",\"\",\"\"]]", bad: false},
		{input: "{}", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ProofParts(c.input)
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
type stopProofPartsWriter struct{}

func (stopProofPartsWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularProofPartsIO(t *testing.T) {
	data := []byte{91, 123, 34, 78, 97, 109, 101, 34, 58, 34, 115, 34, 44, 34, 84, 101, 120, 116, 34, 58, 34, 111, 110, 101, 34, 125, 44, 123, 34, 78, 97, 109, 101, 34, 58, 34, 115, 34, 44, 34, 84, 101, 120, 116, 34, 58, 34, 116, 119, 111, 34, 125, 44, 123, 34, 78, 97, 109, 101, 34, 58, 34, 115, 99, 97, 110, 34, 44, 34, 70, 105, 108, 101, 110, 97, 109, 101, 34, 58, 34, 195, 169, 46, 116, 120, 116, 34, 44, 34, 84, 101, 120, 116, 34, 58, 34, 79, 75, 34, 125, 93}
	var err error
	var out bytes.Buffer
	err = ConvertProofParts(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "[[\"s\",\"\",\"one\"],[\"s\",\"\",\"two\"],[\"scan\",\"é.txt\",\"OK\"]]" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertProofParts(strings.NewReader(string(data)), stopProofPartsWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
