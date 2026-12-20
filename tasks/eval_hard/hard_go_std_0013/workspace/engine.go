package main

import (
	"encoding/hex"
	"errors"
	"io"
	"math"
)

func (r *Reel) Seek(delta int64, whence int) (int64, error) {
	from := int64(0)
	switch whence {
	case io.SeekStart:
	case io.SeekCurrent:
		from = r.pos
	case io.SeekEnd:
		from = r.size
	default:
		return r.pos, errors.New("invalid whence")
	}
	if delta < -from || delta > math.MaxInt64-from {
		return r.pos, errors.New("invalid offset")
	}
	r.pos = from + delta
	return r.pos, nil
}
func Solve(in Input) (Output, error) {
	r, e := NewReel(in)
	if e != nil {
		return nil, e
	}
	out := []Result{}
	for _, cmd := range in.Commands {
		if cmd.N < 0 || cmd.N > 4096 {
			return nil, errors.New("invalid read size")
		}
		b := make([]byte, cmd.N)
		n := 0
		switch cmd.Kind {
		case "at":
			n, e = r.ReadAt(b, cmd.At)
			r.pos += int64(n)
		case "read":
			n, e = r.Read(b)
		case "seek":
			_, e = r.Seek(cmd.At, cmd.Whence)
		default:
			return nil, errors.New("invalid command")
		}
		status := "ok"
		if errors.Is(e, io.EOF) {
			status = "eof"
		} else if e != nil {
			status = "invalid"
		}
		out = append(out, Result{r.pos, hex.EncodeToString(b[:n]), status})
	}
	return out, nil
}
