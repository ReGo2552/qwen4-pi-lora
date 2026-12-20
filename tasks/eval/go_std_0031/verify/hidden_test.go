package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

type lastChunk struct {
	b   string
	err error
}

func (l *lastChunk) Read(p []byte) (int, error) { n := copy(p, l.b); l.b = l.b[n:]; return n, l.err }

type shortSink struct{}

func (shortSink) Write(p []byte) (int, error) { return len(p) - 1, nil }
func TestHoldoutBreaks(t *testing.T) {
	for _, tc := range []struct {
		name string
		r    io.Reader
		want string
	}{{"same read EOF", &lastChunk{"a\r\nb\r", io.EOF}, "a\nb\n"}, {"boundary", iotest.OneByteReader(strings.NewReader("\r\r\n\xff")), "\n\n\xff"}, {"empty", strings.NewReader(""), ""}} {
		var w bytes.Buffer
		if e := NormalizeBreaks(tc.r, &w); e != nil || w.String() != tc.want {
			t.Errorf("%s: %q err %v", tc.name, w.String(), e)
		}
	}
	sentinel := errors.New("source stopped")
	var w bytes.Buffer
	if e := NormalizeBreaks(&lastChunk{"line\r", sentinel}, &w); !errors.Is(e, sentinel) || w.String() != "line\n" {
		t.Errorf("final read: %q %v", w.String(), e)
	}
	if e := NormalizeBreaks(strings.NewReader("abc"), shortSink{}); !errors.Is(e, io.ErrShortWrite) {
		t.Errorf("short sink: %v", e)
	}
}
