package main

import (
	"errors"
)

func (c *cursor) next() (byte, error) {
	if c.off == len(c.b) {
		return 0, errors.New("truncated track")
	}
	v := c.b[c.off]
	c.off++
	return v, nil
}
func (c *cursor) vlq() (int, error) {
	n := 0
	for i := 0; i < 4; i++ {
		v, e := c.next()
		if e != nil {
			return 0, e
		}
		n = n<<7 | int(v&127)
		if v < 128 {
			return n, nil
		}
	}
	return 0, errors.New("long VLQ")
}
func (c *cursor) take(n int) ([]byte, error) {
	if n > len(c.b)-c.off {
		return nil, errors.New("truncated body")
	}
	v := c.b[c.off : c.off+n]
	c.off += n
	return v, nil
}
func parseTrack(b []byte, track int) ([]event, error) {
	c := cursor{b: b}
	tick := int64(0)
	running := byte(0)
	out := []event{}
	for seq := 0; ; seq++ {
		dt, e := c.vlq()
		if e != nil {
			return nil, e
		}
		tick += int64(dt)
		status, e := c.next()
		if e != nil {
			return nil, e
		}
		if status < 128 {
			if running == 0 {
				return nil, errors.New("orphaned running status")
			}
			status = running
		}
		ev := event{tick: tick, track: track, serial: seq}
		switch {
		case status < 0xf0:
			running = status
			n := 2
			if status>>4 == 12 || status>>4 == 13 {
				n = 1
			}
			body, e := c.take(n)
			if e != nil {
				return nil, e
			}
			for _, v := range body {
				if v > 127 {
					return nil, errors.New("status in data")
				}
			}
			if status>>4 == 9 && body[1] != 0 {
				ev.channel = int(status & 15)
				ev.note = int(body[0])
				ev.emit = true
				out = append(out, ev)
			}
		case status == 0xff:
			kind, e := c.next()
			if e != nil {
				return nil, e
			}
			n, e := c.vlq()
			if e != nil {
				return nil, e
			}
			body, e := c.take(n)
			if e != nil {
				return nil, e
			}
			if kind == 0x2f {
				if n != 0 || c.off != len(b) {
					return nil, errors.New("invalid end of track")
				}
				return out, nil
			}
			if kind == 0x51 {
				if n != 3 {
					return nil, errors.New("invalid tempo")
				}
				ev.tempo = int64(body[0])<<16 | int64(body[1])<<8 | int64(body[2])
				if ev.tempo == 0 {
					return nil, errors.New("zero tempo")
				}
				out = append(out, ev)
			}
		case status == 0xf0 || status == 0xf7:
			running = 0
			n, e := c.vlq()
			if e != nil {
				return nil, e
			}
			if _, e = c.take(n); e != nil {
				return nil, e
			}
		default:
			return nil, errors.New("unsupported status")
		}
	}
}
