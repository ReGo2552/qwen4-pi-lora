package chunkflushadapter

import (
	"io"
)

func EmitRows(w io.Writer, flush func() error, rows []string) error {
	for _, line := range rows {
		part := []byte(line + "\n")
		n, e := w.Write(part)
		if e != nil {
			return e
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		if e := flush(); e != nil {
			return e
		}
	}
	return nil
}
