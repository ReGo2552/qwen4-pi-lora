package oilstencil

import (
	"io"
)

func (p *Port) ReadAt(pos int64) (byte, error) {
	if _, e := p.r.Seek(pos, io.SeekStart); e != nil {
		return 0, e
	}
	var b [1]byte
	_, e := io.ReadFull(p.r, b[:])
	return b[0], e
}
