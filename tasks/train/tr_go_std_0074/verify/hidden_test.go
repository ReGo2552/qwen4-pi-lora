package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalBenchColumns(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "BenchmarkOne 2 7 ns/op\nBenchmarkTwo 4 9 B/op\nBenchmarkThree/sub 8 1.2 MB/s 55 ns/op", want: "BenchmarkOne=7\nBenchmarkThree/sub=55", bad: false},
		{input: "BenchmarkX 1 wrong ns/op", want: "", bad: true},
		{input: "pkg: test\nok local", want: "", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := BenchColumns(c.input)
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
type stopBenchColumnsWriter struct{}

func (stopBenchColumnsWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularBenchColumnsIO(t *testing.T) {
	data := []byte{66, 101, 110, 99, 104, 109, 97, 114, 107, 79, 110, 101, 32, 50, 32, 55, 32, 110, 115, 47, 111, 112, 10, 66, 101, 110, 99, 104, 109, 97, 114, 107, 84, 119, 111, 32, 52, 32, 57, 32, 66, 47, 111, 112, 10, 66, 101, 110, 99, 104, 109, 97, 114, 107, 84, 104, 114, 101, 101, 47, 115, 117, 98, 32, 56, 32, 49, 46, 50, 32, 77, 66, 47, 115, 32, 53, 53, 32, 110, 115, 47, 111, 112}
	var err error
	var out bytes.Buffer
	err = ConvertBenchColumns(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "BenchmarkOne=7\nBenchmarkThree/sub=55" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertBenchColumns(strings.NewReader(string(data)), stopBenchColumnsWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
