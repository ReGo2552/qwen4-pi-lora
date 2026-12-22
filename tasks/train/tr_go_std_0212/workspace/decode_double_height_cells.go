package doubleheightcells

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type document struct {
	Width int
	Rows  [][]string
}

func decodeDoubleHeightCells(raw string) (document, error) {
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

	if d.Width < 1 || d.Width > 1000 {
		return d, fmt.Errorf("width")
	}
	for _, r := range d.Rows {
		if len(r) != d.Width {
			return d, fmt.Errorf("row length")
		}
		for _, s := range r {
			switch s {
			case ".", "DH", "SH", "HIDE", "SHOW":
			default:
				if len(s) != 1 || s[0] < 'A' || s[0] >= 'Z' {
					return d, fmt.Errorf("unknown cell %q", s)
				}
			}
		}
	}
	return d, nil
}
