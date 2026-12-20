package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

func readRaster(rd *bytes.Reader, r *raster) error {
	for {
		off := rd.Size() - int64(rd.Len())
		n, e := rd.ReadByte()
		if e != nil {
			return fmt.Errorf("missing end at %d: %w", off, e)
		}
		b, e := rd.ReadByte()
		if e != nil {
			return e
		}
		if n != 0 {
			if e := r.paint(bytes.Repeat([]byte{b}, int(n))); e != nil {
				return e
			}
			continue
		}
		switch b {
		case 0:
			if r.y >= r.height {
				return errors.New("row past end")
			}
			r.x = 0
			r.y++
		case 1:
			if rd.Len() != 0 {
				return errors.New("trailing bytes")
			}
			return nil
		case 2:
			var delta [2]byte
			if _, e := io.ReadFull(rd, delta[:]); e != nil {
				return e
			}
			r.x = int(delta[0])
			r.y += int(delta[1])
			if r.x >= r.width || r.y >= r.height {
				return errors.New("delta outside canvas")
			}
		default:
			row, e := literal(rd, int(b))
			if e != nil {
				return e
			}
			if e = r.paint(row); e != nil {
				return e
			}
		}
	}
}

func Solve(in Input) (Output, error) {
	data, e := hex.DecodeString(in.Data)
	if e != nil {
		return nil, e
	}
	r, e := newRaster(in.Width, in.Height)
	if e != nil {
		return nil, e
	}
	if e = readRaster(bytes.NewReader(data), r); e != nil {
		return nil, e
	}
	return r.rows, nil
}
