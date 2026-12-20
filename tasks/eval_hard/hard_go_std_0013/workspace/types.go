package main

import (
	"errors"
	"io"
	"sort"
)

type Part struct {
	Source             string
	Start, Len, Repeat int64
	Fill               int
}
type Command struct {
	Kind      string
	N, Whence int
	At        int64
}
type Input struct {
	Sources  map[string]string
	Parts    []Part
	Commands []Command
}
type Result struct {
	Position     int64
	Data, Status string
}
type Output = []Result
type segment struct {
	end, n int64
	source []byte
	fill   byte
}
type Reel struct {
	spans     []segment
	size, pos int64
}

var _ io.ReadSeeker = (*Reel)(nil)
var _ io.ReaderAt = (*Reel)(nil)

func NewReel(in Input) (*Reel, error) {
	r := &Reel{}
	const largest = int64(1) << 40
	for _, p := range in.Parts {
		if p.Len < 0 || p.Repeat < 1 || p.Start < 0 || p.Len > (largest-r.size)/p.Repeat {
			return nil, errors.New("invalid part length")
		}
		seg := segment{n: p.Len}
		if p.Source != "" {
			s, ok := in.Sources[p.Source]
			if !ok || p.Start > int64(len(s)) || p.Len > int64(len(s))-p.Start {
				return nil, errors.New("clip outside source")
			}
			seg.source = []byte(s[p.Start : p.Start+p.Len])
		} else {
			if p.Start != 0 || p.Fill < 0 || p.Fill > 255 {
				return nil, errors.New("invalid fill")
			}
			seg.fill = byte(p.Fill)
		}
		if p.Len == 0 {
			continue
		}
		r.size += p.Len * p.Repeat
		seg.end = r.size
		r.spans = append(r.spans, seg)
	}
	return r, nil
}
func (r *Reel) segmentAt(off int64) (segment, int64) {
	index := sort.Search(len(r.spans), func(i int) bool { return r.spans[i].end > off })
	start := int64(0)
	if index > 0 {
		start = r.spans[index-1].end
	}
	return r.spans[index], off - start
}
