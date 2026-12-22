package stemchoice

import (
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strings"
)

type rule struct {
	Pattern string
	Prereqs []string
}
type document struct {
	Target    string
	Rules     []rule
	dir, base string
}

func decodeStemChoice(raw string) (document, error) {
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

	if d.Target == "" || strings.HasSuffix(d.Target, "/") {
		return d, fmt.Errorf("missing basename")
	}
	d.dir, d.base = path.Split(d.Target)
	for j, r := range d.Rules {
		if strings.Count(r.Pattern, "%") != 1 {
			return d, fmt.Errorf("rule %d lacks one %%", j)
		}
		for _, w := range r.Prereqs {
			if strings.ContainsAny(w, " \t") || w == "" {
				return d, fmt.Errorf("bad prerequisite")
			}
		}
	}
	d.dir = ""
	return d, nil
}
