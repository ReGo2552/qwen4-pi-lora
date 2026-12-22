package fielddominance

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type field struct {
	Name, Tag string
	Depth     int
	Exported  bool
}
type candidate struct {
	name         string
	depth, index int
	named        bool
}
type document struct {
	Fields  []field
	columns []candidate
}

func decodeFieldDominance(raw string) (document, error) {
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

	for j, f := range d.Fields {
		if f.Name == "" || f.Depth < 0 || f.Depth > 64 {
			return d, fmt.Errorf("invalid field metadata")
		}
		if !f.Exported || f.Tag == "-" {
			continue
		}
		key, _, _ := strings.Cut(f.Tag, ",")
		named := f.Tag != ""
		if !named {
			key = f.Name
		}
		d.columns = append(d.columns, candidate{key, f.Depth, j, named})
	}
	return d, nil
}
