package committedframes

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type frame struct {
	Page       int
	Value      string
	CommitSize int
}
type document struct {
	Base   []string
	Frames []frame
}

func decodeCommittedFrames(raw string) (document, error) {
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

	valid := func(s string) bool { return s != "" && !strings.Contains(s, ",") }
	if len(d.Base) > 8192 {
		return d, fmt.Errorf("base too large")
	}
	for _, s := range d.Base {
		if !valid(s) {
			return d, fmt.Errorf("invalid base label")
		}
	}
	for _, f := range d.Frames {
		if f.Page < 0 || f.Page > 8192 || f.CommitSize < 0 || f.CommitSize > 8192 || !valid(f.Value) {
			return d, fmt.Errorf("invalid frame for page %d", f.Page)
		}
	}

	return d, nil
}
