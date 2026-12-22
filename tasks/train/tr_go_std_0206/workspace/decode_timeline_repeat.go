package timelinerepeat

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type point struct {
	T    *int
	D, R int
}
type document struct {
	End, StartNumber int
	Timeline         []point
}

func decodeTimelineRepeat(raw string) (document, error) {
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

	if d.End < 0 || d.End > 1000000000 || d.StartNumber < 0 || d.StartNumber > 1000000000 {
		return d, fmt.Errorf("invalid period")
	}
	if d.StartNumber == 0 {
		d.StartNumber = 0
	}
	for _, s := range d.Timeline {
		if s.D < 1 || s.D > 1000000000 || s.R < -1 || s.R > 1000 || s.T != nil && (*s.T < 0 || *s.T > d.End) {
			return d, fmt.Errorf("invalid timeline entry")
		}
	}
	return d, nil
}
