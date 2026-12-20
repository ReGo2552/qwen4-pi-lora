package chunkflushadapter

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

type testableSink struct{ WritePart func([]byte) (int, error) }

func (s testableSink) Write(p []byte) (int, error) { return s.WritePart(p) }

func ChunkFlushAdapter(raw string) (string, error) {

	mode, body, _ := strings.Cut(raw, "|")
	var log strings.Builder
	flushes := 0
	sink := testableSink{func(p []byte) (int, error) {
		if mode == "write-error" {
			return 0, io.ErrClosedPipe
		}
		if mode == "short" && len(p) > 1 {
			log.Write(p[:1])
			return 1, nil
		}
		return log.Write(p)
	}}
	e := EmitRows(sink, func() error {
		flushes++
		if mode == "flush-error" {
			return io.ErrUnexpectedEOF
		}
		return nil
	}, strings.Split(body, ","))
	code := "ok"
	switch e {
	case io.ErrShortWrite:
		code = "short"
	case io.ErrUnexpectedEOF:
		code = "flush"
	case io.ErrClosedPipe:
		code = "write"
	}
	return fmt.Sprintf("%q/%d/%s", log.String(), flushes, code), nil

}
func TestRegularShortAcceptedPart(t *testing.T) {
	input := "short|abc,x"
	got, err := ChunkFlushAdapter(input)
	if err != nil {
		t.Fatalf("short accepted part: %v", err)
	}
	const expected = "\"a\"/0/short"
	if got != expected {
		t.Errorf("short accepted part: got %q; want %q", got, expected)
	}
}

func TestRegularFullRows(t *testing.T) {
	input := "ok|abc,,x"
	got, err := ChunkFlushAdapter(input)
	if err != nil {
		t.Fatalf("full rows: %v", err)
	}
	const expected = "\"abc\\n\\nx\\n\"/3/ok"
	if got != expected {
		t.Errorf("full rows: got %q; want %q", got, expected)
	}
}

func TestRegularFlushAbort(t *testing.T) {
	input := "flush-error|x,y"
	got, err := ChunkFlushAdapter(input)
	if err != nil {
		t.Fatalf("flush abort: %v", err)
	}
	const expected = "\"x\\n\"/1/flush"
	if got != expected {
		t.Errorf("flush abort: got %q; want %q", got, expected)
	}
}
