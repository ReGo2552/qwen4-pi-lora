package listordinals

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type list struct {
	Reversed bool
	Start    *int
	Items    []item
}
type item struct {
	Value *int
	Child *list
}
type document list

func checkList(l *list, n int) error {
	if n > 12 {
		return fmt.Errorf("list nesting limit")
	}
	ok := func(p *int) bool { return p == nil || (*p >= -1000000 && *p <= 1000000) }
	if !ok(l.Start) {
		return fmt.Errorf("start out of range")
	}
	for _, it := range l.Items {
		if !ok(it.Value) {
			return fmt.Errorf("value out of range")
		}
		if it.Child != nil {
			if e := checkList(it.Child, n+1); e != nil {
				return e
			}
		}
	}
	return nil
}
func decodeListOrdinals(raw string) (document, error) {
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

	if e := checkList((*list)(&d), 1); e != nil {
		return d, e
	}
	if d.Start == nil || *d.Start == 0 {
		x := 1
		if d.Reversed {
			x = len(d.Items)
		}
		d.Start = &x
	}
	return d, nil
}
