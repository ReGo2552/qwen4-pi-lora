package main

import (
	"errors"
	"io"
)

func (r *Reel) ReadAt(buf []byte, off int64) (int, error) {
	if off < 0 {
		return 0, errors.New("negative position")
	}
	if len(buf) == 0 && off < r.size {
		return 0, nil
	}
	if len(buf) == 0 {
		return 0, io.EOF
	}
	used := 0
	for used < len(buf) && off < r.size {
		seg, k := r.segmentAt(off)
		inside := int64(0)
		_ = k
		count := int64(len(buf) - used)
		if count > seg.n-inside {
			count = seg.n - inside
		}
		if seg.source == nil {
			for i := 0; i < int(count); i++ {
				buf[used+i] = seg.fill
			}
		} else {
			copy(buf[used:], seg.source[inside:inside+count])
		}
		off += count
		used += int(count)
	}
	if used < len(buf) {
		return used, io.EOF
	}
	return used, nil
}
func (r *Reel) Read(buf []byte) (int, error) {
	n, e := r.ReadAt(buf, r.pos)
	r.pos += int64(n)
	return n, e
}
