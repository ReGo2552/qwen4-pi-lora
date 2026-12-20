package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"
)

func stamp(d time.Duration) string {
	ms := d.Milliseconds()
	h := ms / 3600000
	m := ms / 60000
	s := (ms / 1000) % 60
	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, ms%1000)
}

type cue struct {
	start, end time.Duration
	text       string
}

func parseCue(line string) (cue, error) {
	f := strings.SplitN(line, "\t", 3)
	if len(f) != 3 || strings.TrimSpace(f[2]) == "" {
		return cue{}, fmt.Errorf("invalid cue")
	}
	a, e := time.ParseDuration(f[0])
	if e != nil {
		return cue{}, e
	}
	b, e := time.ParseDuration(f[1])
	if e != nil || a < 0 || b <= a {
		return cue{}, fmt.Errorf("invalid interval")
	}
	return cue{a, b, f[2]}, nil
}
func WriteCutlist(in io.Reader, out io.Writer) error {
	s := bufio.NewScanner(in)
	n := 0
	for s.Scan() {
		if strings.TrimSpace(s.Text()) == "" {
			continue
		}
		c, e := parseCue(s.Text())
		if e != nil {
			return e
		}
		n++
		if _, e = fmt.Fprintf(out, "%d\n%s --> %s\n%s\n\n", n, stamp(c.start), stamp(c.end), c.text); e != nil {
			return e
		}
	}
	return s.Err()
}
