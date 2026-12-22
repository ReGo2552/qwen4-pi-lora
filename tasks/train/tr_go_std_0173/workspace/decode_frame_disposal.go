package framedisposal

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type frame struct {
	X                      int
	Pixels, Blend, Dispose string
}
type document struct {
	Width  int
	Frames []frame
}

func decodeFrameDisposal(raw string) (document, error) {
	var d document
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&d); e != nil {
		return d, e
	}
	var extra any
	if e := dec.Decode(&extra); e != io.EOF {
		return d, fmt.Errorf("extra data after document")
	}

	if d.Width < 1 || d.Width > 128 || len(d.Frames) == 0 {
		return d, fmt.Errorf("empty film")
	}
	for i := range d.Frames {
		f := &d.Frames[i]
		if f.Blend == "" {
			f.Blend = "over"
		}
		if f.Dispose == "" {
			f.Dispose = "none"
		}
		if f.X < 0 || len(f.Pixels) == 0 || f.X > d.Width-len(f.Pixels) {
			return d, fmt.Errorf("bad rectangle %d", i)
		}
		if f.Blend != "source" && f.Blend != "over" {
			return d, fmt.Errorf("bad blend")
		}
		if f.Dispose != "none" && f.Dispose != "background" && f.Dispose != "previous" {
			return d, fmt.Errorf("bad dispose")
		}
		for _, p := range f.Pixels {
			if p != '.' && (p < 'A' || p > 'Z') {
				return d, fmt.Errorf("illegal pixel")
			}
		}
	}
	return d, nil
}
