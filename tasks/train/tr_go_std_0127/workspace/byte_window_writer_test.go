package bytewindowwriter

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

type bounded struct {
	room int
	buf  bytes.Buffer
}

func (b *bounded) Write(p []byte) (int, error) {
	n := min(len(p), b.room)
	b.room -= n
	return b.buf.Write(p[:n])
}

func ByteWindowWriter(raw string) (string, error) {

	var skip, take, room int
	hdr, body, _ := strings.Cut(raw, "|")
	fmt.Sscan(hdr, &skip, &take, &room)
	dest := &bounded{room: room}
	s := SliceWriter{dest, skip, take}
	var receipts []string
	for _, chunk := range strings.Split(body, ",") {
		n, e := s.Write([]byte(chunk))
		receipts = append(receipts, fmt.Sprintf("%d:%t", n, e != nil))
		if e != nil {
			dest.room += 100
			n, e = s.Write([]byte(chunk)[n:])
			receipts = append(receipts, fmt.Sprintf("%d:%t", n, e != nil))
		}
	}
	return strings.Join(receipts, " ") + "/" + dest.buf.String(), nil

}
func TestRegularRetrySlice(t *testing.T) {
	input := "2 4 2|abcdefZ"
	got, err := ByteWindowWriter(input)
	if err != nil {
		t.Fatalf("retry slice: %v", err)
	}
	const expected = "4:true 3:false/cdef"
	if got != expected {
		t.Errorf("retry slice: got %q; want %q", got, expected)
	}
}

func TestRegularSeparatePrefix(t *testing.T) {
	input := "3 2 9|a,bc,d,ef"
	got, err := ByteWindowWriter(input)
	if err != nil {
		t.Fatalf("separate prefix: %v", err)
	}
	const expected = "1:false 2:false 1:false 2:false/de"
	if got != expected {
		t.Errorf("separate prefix: got %q; want %q", got, expected)
	}
}

func TestRegularEmptyWindow(t *testing.T) {
	input := "1 0 0|abc"
	got, err := ByteWindowWriter(input)
	if err != nil {
		t.Fatalf("empty window: %v", err)
	}
	const expected = "3:false/"
	if got != expected {
		t.Errorf("empty window: got %q; want %q", got, expected)
	}
}
