package repeatedcolumn

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type cell struct{ rep, def, val int }
type document struct {
	Levels [][]int
	cells  []cell
}

func decodeRepeatedColumn(raw string) (document, error) {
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

	for j, r := range d.Levels {
		if len(r) != 3 || r[0] < 0 || r[0] > 1 || r[1] < 0 || r[1] > 3 || r[1] != 3 && r[2] != 0 {
			return d, fmt.Errorf("level tuple %d", j)
		}
		x := cell{r[0], r[1], r[2]}
		if x.def == 1 && x.rep == 0 {
			return d, fmt.Errorf("empty continuation")
		}
		d.cells = append(d.cells, x)
	}
	return d, nil
}
