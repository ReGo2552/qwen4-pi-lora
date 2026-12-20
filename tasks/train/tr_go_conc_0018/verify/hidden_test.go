package reliefmirror

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
)

func benchReceive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("capture stalled")
	}
	var zero T
	return zero
}

func TestDetachBeforePipeAcceptsWholeBlock(t *testing.T) {
	var archive bytes.Buffer
	displayErr := errors.New("review closed by operator")
	scanErr := errors.New("source interrupted after calibration")
	readPrefix := make(chan string, 1)
	allowClose := make(chan struct{})
	end := make(chan Result, 1)
	go func() {
		end <- Run(func(w io.Writer) error {
			for _, block := range []string{"012345", "/later", "/last"} {
				n, err := io.WriteString(w, block)
				if err != nil {
					return err
				}
				if n != len(block) {
					return fmt.Errorf("partial committed block: %d bytes", n)
				}
			}
			return scanErr
		}, &archive, func(r io.Reader) error {
			chunk := make([]byte, 2)
			n, _ := io.ReadFull(r, chunk)
			readPrefix <- string(chunk[:n])
			<-allowClose
			return displayErr
		})
	}()
	prefix := benchReceive(t, readPrefix)
	close(allowClose)
	if prefix != "01" {
		t.Fatalf("preview read %q instead of its first samples", prefix)
	}
	got := benchReceive(t, end)
	if got != (Result{Archived: 17, SourceErr: scanErr, PreviewErr: displayErr}) || archive.String() != "012345/later/last" {
		t.Fatalf("the optional viewer affected archive data or source error: %+v / %q", got, archive.String())
	}
}

type oneByteArchive struct {
	written []byte
	closed  bool
}

func (a *oneByteArchive) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	a.written = append(a.written, p[0])
	return 1, nil
}
func (a *oneByteArchive) Close() error { a.closed = true; return nil }

func TestCommitFailureNeverLooksLikePreviewDetach(t *testing.T) {
	arch := new(oneByteArchive)
	var preview []byte
	done := make(chan Result, 1)
	go func() {
		done <- Run(func(w io.Writer) error { _, e := io.WriteString(w, "solid"); return e }, arch, func(r io.Reader) error {
			b, e := io.ReadAll(r)
			preview = b
			return e
		})
	}()
	r := benchReceive(t, done)
	if r.SourceErr != io.ErrShortWrite || r.PreviewErr != io.ErrShortWrite || r.Archived != 1 {
		t.Fatalf("short archive write swallowed: %+v", r)
	}
	if arch.closed || string(arch.written) != "s" || len(preview) != 0 {
		t.Fatalf("unexpected archive lifetime or partial preview: %v %q %q", arch.closed, arch.written, preview)
	}
}

func TestConcurrentCapturesDoNotSharePipeState(t *testing.T) {
	ready := make(chan struct{})
	completed := make(chan string, 2)
	for _, mark := range []string{"p", "q"} {
		go func(label string) {
			<-ready
			var archive bytes.Buffer
			r := Run(func(w io.Writer) error {
				for i := 0; i < 5; i++ {
					if _, err := io.WriteString(w, label); err != nil {
						return err
					}
				}
				return nil
			}, &archive, func(r io.Reader) error {
				if label == "p" {
					_, err := io.CopyN(io.Discard, r, 2)
					return err
				}
				_, err := io.Copy(io.Discard, r)
				return err
			})
			if r.SourceErr != nil || r.PreviewErr != nil || r.Archived != 5 || archive.String() != strings.Repeat(label, 5) {
				completed <- fmt.Sprintf("%s: %+v %q", label, r, archive.String())
				return
			}
			completed <- ""
		}(mark)
	}
	close(ready)
	for i := 0; i < 2; i++ {
		if e := benchReceive(t, completed); e != "" {
			t.Error(e)
		}
	}
}
