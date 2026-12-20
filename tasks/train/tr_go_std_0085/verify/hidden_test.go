package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalARMembers(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "ITxhcmNoPgpvZGQvICAgICAgICAgICAgMCAgICAgICAgICAgMCAgICAgMCAgICAgMTAwNjQ0ICAxICAgICAgICAgYAp4CmV2ZW4vICAgICAgICAgICAwICAgICAgICAgICAwICAgICAwICAgICAxMDA2NDQgIDIgICAgICAgICBgCnl5ZW1wdHkvICAgICAgICAgIDAgICAgICAgICAgIDAgICAgIDAgICAgIDEwMDY0NCAgMCAgICAgICAgIGAK", want: "odd,even,empty", bad: false},
		{input: "ITxhcmNoPgpib29rLyAgICAgICAgICAgMCAgICAgICAgICAgMCAgICAgMCAgICAgMTAwNjQ0ICAwICAgICAgICAgYAo=", want: "book", bad: false},
		{input: "ITxhcmNoPgphLyAgICAgICAgICAgICAgMCAgICAgICAgICAgMCAgICAgMCAgICAgMTAwNjQ0ICAxICAgICAgICAgYAp4IQ==", want: "", bad: true},
		{input: "ITxhcmNoPgphLyAgICAgICAgICAgICAgMCAgICAgICAgICAgMCAgICAgMCAgICAgMTAwNjQ0ICA0ICAgICAgICAgYAoxMjM=", want: "", bad: true},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := ARMembers(c.input)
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
type stopARMembersWriter struct{}

func (stopARMembersWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularARMembersIO(t *testing.T) {
	data := []byte{33, 60, 97, 114, 99, 104, 62, 10, 111, 100, 100, 47, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 48, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 48, 32, 32, 32, 32, 32, 48, 32, 32, 32, 32, 32, 49, 48, 48, 54, 52, 52, 32, 32, 49, 32, 32, 32, 32, 32, 32, 32, 32, 32, 96, 10, 120, 10, 101, 118, 101, 110, 47, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 48, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 48, 32, 32, 32, 32, 32, 48, 32, 32, 32, 32, 32, 49, 48, 48, 54, 52, 52, 32, 32, 50, 32, 32, 32, 32, 32, 32, 32, 32, 32, 96, 10, 121, 121, 101, 109, 112, 116, 121, 47, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 48, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 48, 32, 32, 32, 32, 32, 48, 32, 32, 32, 32, 32, 49, 48, 48, 54, 52, 52, 32, 32, 48, 32, 32, 32, 32, 32, 32, 32, 32, 32, 96, 10}
	var err error
	var out bytes.Buffer
	err = ConvertARMembers(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "odd,even,empty" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertARMembers(strings.NewReader(string(data)), stopARMembersWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}
