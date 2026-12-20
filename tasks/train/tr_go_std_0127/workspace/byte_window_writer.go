package bytewindowwriter

import (
	"io"
)

type SliceWriter struct {
	Dst        io.Writer
	Skip, Take int
}

func (s *SliceWriter) Write(p []byte) (int, error) {
	skipped := min(len(p), s.Skip)
	s.Skip -= skipped
	rest := p[skipped:]
	wanted := min(len(rest), s.Take)
	if wanted == 0 {
		return len(p), nil
	}
	n, e := s.Dst.Write(rest[:wanted])
	s.Take -= wanted
	if e != nil {
		return skipped + n, e
	}
	if n != wanted {
		return skipped + n, io.ErrShortWrite
	}
	return len(p), nil
}
