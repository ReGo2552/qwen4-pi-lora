package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalEndpointCards(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "[fe80::1%lo]:443\nroom:77", want: "fe80::1%lo | 443\nroom | 77", bad: false},
		{input: "desk:65535", want: "desk | 65535", bad: false},
		{input: ":20", want: "", bad: true},
		{input: "localhost:0", want: "", bad: true},
		{input: "::1:80", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := EndpointCards(c.input)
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
type stopEndpointCardsWriter struct{}

func (stopEndpointCardsWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularEndpointCardsIO(t *testing.T) {
	data := []byte{91, 102, 101, 56, 48, 58, 58, 49, 37, 108, 111, 93, 58, 52, 52, 51, 10, 114, 111, 111, 109, 58, 55, 55}
	var err error
	var out bytes.Buffer
	err = ConvertEndpointCards(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "fe80::1%lo | 443\nroom | 77" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertEndpointCards(strings.NewReader(string(data)), stopEndpointCardsWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
