package reliefmirror

import "io"

// mirrorSink commits a whole block to the archive before offering that block
// to the optional preview. Its owner is the capture goroutine.
type mirrorSink struct {
	archive  io.Writer
	viewer   *io.PipeWriter
	archived int64
}

func (s *mirrorSink) Write(data []byte) (int, error) {
	committed, err := s.archive.Write(data)
	s.archived += int64(committed)
	if err != nil {
		return committed, err
	}
	if committed != len(data) {
		return committed, io.ErrShortWrite
	}
	if s.viewer == nil || committed == 0 {
		return committed, nil
	}
	if _, err := s.viewer.Write(data); err != nil {
		return committed, err
	}
	return committed, nil
}
