package reliefmirror

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"time"
)

func waitForResult(t *testing.T, run func() Result) Result {
	t.Helper()
	done := make(chan Result, 1)
	go func() { done <- run() }()
	select {
	case v := <-done:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("capture did not join the preview")
	}
	return Result{}
}

func TestReviewOneByteStillArchivesBothBlocks(t *testing.T) {
	var saved bytes.Buffer
	incomplete := errors.New("scanner lost contact")
	viewed := byte(0)
	r := waitForResult(t, func() Result {
		return Run(func(w io.Writer) error {
			for _, block := range []string{"relief", "-tail"} {
				if _, err := io.WriteString(w, block); err != nil {
					return err
				}
			}
			return incomplete
		}, &saved, func(r io.Reader) error {
			sample := []byte{0}
			_, err := io.ReadFull(r, sample)
			viewed = sample[0]
			return err
		})
	})
	if r.SourceErr != incomplete || r.PreviewErr != nil || r.Archived != 11 {
		t.Fatalf("detaching the preview changed the capture result: %+v", r)
	}
	if viewed != 'r' || saved.String() != "relief-tail" {
		t.Fatalf("first byte=%q archive=%q", viewed, saved.String())
	}
}

func TestActiveViewReceivesSourceError(t *testing.T) {
	var archive, screen bytes.Buffer
	scannerErr := errors.New("last scan was incomplete")
	r := waitForResult(t, func() Result {
		return Run(func(w io.Writer) error {
			if _, err := io.WriteString(w, "depth"); err != nil {
				return err
			}
			return scannerErr
		}, &archive, func(r io.Reader) error {
			_, err := io.Copy(&screen, r)
			return err
		})
	})
	if r.SourceErr != scannerErr || r.PreviewErr != scannerErr || archive.String() != "depth" || screen.String() != "depth" {
		t.Fatalf("unexpected source or preview result (%+v), archive %q, screen %q", r, archive.String(), screen.String())
	}
}

func TestAHeadlessCapture(t *testing.T) {
	var archive bytes.Buffer
	r := Run(func(w io.Writer) error { _, err := io.WriteString(w, "ridge"); return err }, &archive, nil)
	if r != (Result{Archived: 5}) || archive.String() != "ridge" {
		t.Fatal(r, archive.String())
	}
}

func TestReviewCanLeaveBeforeItsFirstRead(t *testing.T) {
	var saved bytes.Buffer
	viewErr := errors.New("preview tab dismissed")
	result := waitForResult(t, func() Result {
		return Run(func(w io.Writer) error {
			_, err := io.WriteString(w, "profile")
			return err
		}, &saved, func(io.Reader) error { return viewErr })
	})
	if result != (Result{Archived: 7, PreviewErr: viewErr}) || saved.String() != "profile" {
		t.Fatalf("preview error affected the archive: %+v / %q", result, saved.String())
	}
}
