package indirectnodes

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

type part struct {
	Name           string
	Base           int
	Preamble, Body string
}
type document struct {
	Parts []part
	Tags  []int
}

func decodeIndirectNodes(raw string) (document, error) {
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

	last := -1
	names := map[string]bool{}
	for _, v := range d.Parts {
		if names[v.Name] || v.Name == "" || v.Base < 0 || v.Base > 1<<30 || v.Base < last || v.Body == "" {
			return d, fmt.Errorf("invalid split directory")
		}
		names[v.Name] = true
		last = v.Base + utf8.RuneCountInString(v.Body)
	}
	for _, pos := range d.Tags {
		if pos < 0 {
			return d, fmt.Errorf("negative tag")
		}
	}
	return d, nil
}
