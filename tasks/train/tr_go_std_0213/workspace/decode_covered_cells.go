package coveredcells

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type cell struct {
	Value        string
	Repeat, Span int
	Covered      bool
}
type sheetRow struct {
	Repeat int
	Cells  []cell
}
type document struct{ Rows []sheetRow }

func decodeCoveredCells(raw string) (document, error) {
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

	for j := range d.Rows {
		r := &d.Rows[j]
		if r.Repeat == 0 {
			r.Repeat = len(r.Cells)
		}
		if r.Repeat < 1 || r.Repeat > 256 {
			return d, fmt.Errorf("row repeat")
		}
		for k := range r.Cells {
			c := &r.Cells[k]
			if c.Repeat == 0 {
				c.Repeat = 1
			}
			if c.Repeat < 1 || c.Repeat > 256 || c.Span < 0 || c.Span > 256 || c.Covered && (c.Value != "" || c.Span != 0) {
				return d, fmt.Errorf("bad cell")
			}
		}
	}
	return d, nil
}
