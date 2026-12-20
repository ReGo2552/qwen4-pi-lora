package pcmenvelope

import (
	"bytes"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

func Pcm24Envelope(raw string) (string, error) {

	h, s, _ := strings.Cut(raw, "|")
	k, _ := strconv.Atoi(h)
	data, e := hex.DecodeString(s)
	if e != nil {
		return "", e
	}
	rows, e := Envelope(iotest.OneByteReader(bytes.NewReader(data)), k)
	if e != nil {
		return "", e
	}
	out := make([]string, len(rows))
	for i, v := range rows {
		out[i] = strconv.Itoa(int(v))
	}
	return strings.Join(out, ","), nil

}
func TestRegularNegativeUnity(t *testing.T) {
	input := "1|ffffff"
	got, err := Pcm24Envelope(input)
	if err != nil {
		t.Fatalf("negative unity: %v", err)
	}
	const expected = "1"
	if got != expected {
		t.Errorf("negative unity: got %q; want %q", got, expected)
	}
}

func TestRegularTwoAndTail(t *testing.T) {
	input := "2|010000fdffff000080"
	got, err := Pcm24Envelope(input)
	if err != nil {
		t.Fatalf("two and tail: %v", err)
	}
	const expected = "3,8388608"
	if got != expected {
		t.Errorf("two and tail: got %q; want %q", got, expected)
	}
}

func TestRegularShortSample(t *testing.T) {
	input := "2|0000"
	got, err := Pcm24Envelope(input)
	if err == nil {
		t.Fatalf("invalid short sample: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
