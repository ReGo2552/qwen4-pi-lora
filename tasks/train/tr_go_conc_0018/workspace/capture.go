package reliefmirror

import "io"

// Capture receives a writer for scanner output. A capture calls it sequentially
// and returns the first error that makes the scan incomplete.
type Capture func(io.Writer) error

// Preview may stop between any two bytes. It is not the authoritative sink.
type Preview func(io.Reader) error

type Result struct {
	Archived   int64
	SourceErr  error
	PreviewErr error
}

// Run executes one isolated capture. The archive belongs to the caller; only
// the pipe made for this capture is closed here.
func Run(capture Capture, archive io.Writer, preview Preview) Result {
	sink := &mirrorSink{archive: archive}
	if preview == nil {
		err := capture(sink)
		return Result{Archived: sink.archived, SourceErr: err}
	}

	feed, writer := io.Pipe()
	reviewed := make(chan error, 1)
	go func() {
		err := preview(feed)
		_ = feed.Close()
		reviewed <- err
	}()
	sink.viewer = writer
	err := capture(sink)
	_ = writer.CloseWithError(err)
	return Result{Archived: sink.archived, SourceErr: err, PreviewErr: <-reviewed}
}
