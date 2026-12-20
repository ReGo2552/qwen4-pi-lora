package lspbodyframer

import (
	"bufio"
	"io"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

func LspBodyFramer(raw string) (string, error) {

	r := bufio.NewReader(iotest.OneByteReader(strings.NewReader(raw)))
	var msgs []string
	for {
		if _, e := r.Peek(1); e == io.EOF {
			break
		}
		b, e := NextMessage(r)
		if e != nil {
			return "", e
		}
		msgs = append(msgs, strconv.Quote(string(b)))
	}
	return strings.Join(msgs, " "), nil

}
func TestRegularDuplicateZero(t *testing.T) {
	input := "Content-Length: 0\r\ncontent-length: 1\r\n\r\nx"
	got, err := LspBodyFramer(input)
	if err == nil {
		t.Fatalf("invalid duplicate zero: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularTwoFrames(t *testing.T) {
	input := "content-length:2\r\n\r\nжContent-Length: 0\r\n\r\n"
	got, err := LspBodyFramer(input)
	if err != nil {
		t.Fatalf("two frames: %v", err)
	}
	const expected = "\"ж\" \"\""
	if got != expected {
		t.Errorf("two frames: got %q; want %q", got, expected)
	}
}

func TestRegularBareLf(t *testing.T) {
	input := "Content-Length: 1\n\nx"
	got, err := LspBodyFramer(input)
	if err == nil {
		t.Fatalf("invalid bare lf: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
