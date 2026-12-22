package recordoverlays

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type item struct {
	Name, Redefines string
	Bytes, Occurs   int
}
type document struct{ Fields []item }

func decodeRecordOverlays(raw string) (document, error) {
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

	if len(d.Fields) == 0 {
		return d, fmt.Errorf("no declarations")
	}
	known := map[string]bool{}
	for i := range d.Fields {
		v := &d.Fields[i]
		if v.Occurs == 0 {
			v.Occurs = v.Bytes
		}
		if v.Name == "" || known[v.Name] || v.Bytes < 1 || v.Bytes > 1000000 || v.Occurs < 1 || v.Occurs > 1000000 {
			return d, fmt.Errorf("invalid field %d", i)
		}
		if v.Redefines != "" && !known[v.Redefines] {
			return d, fmt.Errorf("unknown field %q", v.Redefines)
		}
		known[v.Name] = true
	}
	return d, nil
}
