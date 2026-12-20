package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

type Summary struct {
	Channels   int
	SampleRate int
	Frames     int64
}

func WaveInfo(in io.Reader) (Summary, error) {
	var h [12]byte
	bad := func() (Summary, error) { return Summary{}, fmt.Errorf("invalid wave") }
	if _, e := io.ReadFull(in, h[:]); e != nil {
		return Summary{}, e
	}
	size := int64(binary.LittleEndian.Uint32(h[4:8]))
	if string(h[:4]) != "RIFF" || string(h[8:]) != "WAVE" || size < 4 {
		return bad()
	}
	r := &io.LimitedReader{R: in, N: size - 4}
	var sum Summary
	align := 0
	data := int64(-1)
	for r.N > 0 {
		var c [8]byte
		if _, e := io.ReadFull(r, c[:]); e != nil {
			return Summary{}, e
		}
		n := int64(binary.LittleEndian.Uint32(c[4:]))
		if n > r.N {
			return bad()
		}
		remaining := n
		switch string(c[:4]) {
		case "fmt ":
			if align != 0 || n < 16 {
				return bad()
			}
			var f [16]byte
			if _, e := io.ReadFull(r, f[:]); e != nil {
				return Summary{}, e
			}
			le := binary.LittleEndian
			sum.Channels = int(le.Uint16(f[2:]))
			sum.SampleRate = int(le.Uint32(f[4:]))
			align = int(le.Uint16(f[12:]))
			if le.Uint16(f[:]) != 1 || sum.Channels < 1 || sum.Channels > 8 || sum.SampleRate <= 0 || align != 2*sum.Channels || le.Uint16(f[14:]) != 16 {
				return bad()
			}
			remaining -= 16
		case "data":
			if data >= 0 {
				return bad()
			}
			data = n
		}
		if _, e := io.CopyN(io.Discard, r, remaining); e != nil {
			return Summary{}, e
		}
	}
	if align == 0 || data < 0 || data%int64(align) != 0 {
		return bad()
	}
	sum.Frames = data / int64(align)
	return sum, nil
}
