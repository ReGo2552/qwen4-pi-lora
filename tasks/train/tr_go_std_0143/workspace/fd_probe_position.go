package fdprobeposition

import (
	"errors"
	"fmt"
	"io"
)

func ReadTag(rs io.ReadSeeker, offset int64) (tag string, err error) {
	if offset < 0 {
		return "", fmt.Errorf("negative position")
	}
	saved, e := rs.Seek(0, io.SeekCurrent)
	if e != nil {
		return "", e
	}
	defer func() {
		_, back := rs.Seek(saved, io.SeekCurrent)
		if back != nil {
			tag = ""
			err = errors.Join(err, back)
		}
	}()
	if _, e := rs.Seek(offset, io.SeekStart); e != nil {
		return "", e
	}
	var b [4]byte
	if _, e := io.ReadFull(rs, b[:]); e != nil {
		return "", e
	}
	return string(b[:]), nil
}
