package decodeddrainreader

import (
	"io"
	"strconv"
	"strings"
	"testing"
)

type lastRead struct {
	data     []byte
	terminal error
}

func (r *lastRead) Read(p []byte) (int, error) {
	n := copy(p, r.data)
	r.data = r.data[n:]
	if len(r.data) == 0 {
		return n, r.terminal
	}
	return n, nil
}

func DecodedDrainReader(raw string) (string, error) {

	f := strings.SplitN(raw, "|", 3)
	n, _ := strconv.Atoi(f[0])
	terminal := io.EOF
	if f[1] == "bad" {
		terminal = io.ErrUnexpectedEOF
	}
	out, e := ReadSuffix(&lastRead{[]byte(f[2]), terminal}, n)
	if e != nil {
		return "", e
	}
	return string(out), nil

}
func TestRegularDataWithEof(t *testing.T) {
	input := "3|ok|abcdefghi"
	got, err := DecodedDrainReader(input)
	if err != nil {
		t.Fatalf("data with eof: %v", err)
	}
	const expected = "ghi"
	if got != expected {
		t.Errorf("data with eof: got %q; want %q", got, expected)
	}
}

func TestRegularWideRing(t *testing.T) {
	input := "12|ok|abc"
	got, err := DecodedDrainReader(input)
	if err != nil {
		t.Fatalf("wide ring: %v", err)
	}
	const expected = "abc"
	if got != expected {
		t.Errorf("wide ring: got %q; want %q", got, expected)
	}
}

func TestRegularNonEofReadFailure(t *testing.T) {
	input := "3|bad|abc"
	got, err := DecodedDrainReader(input)
	if err == nil {
		t.Fatalf("invalid non EOF read failure: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
