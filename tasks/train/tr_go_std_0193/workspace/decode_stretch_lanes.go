package stretchlanes

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type document struct {
	Samples string
	Target  int
}

func decodeStretchLanes(raw string) (document, error) {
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

	if len(d.Samples) == 0 || len(d.Samples) > 4096 || d.Target < 0 || d.Target > 1000 {
		return d, fmt.Errorf("invalid strip")
	}
	for _, r := range d.Samples {
		if r != '#' && r != '.' {
			return d, fmt.Errorf("unknown border mark")
		}
	}
	if !strings.Contains(d.Samples, "#") {
		d.Samples = d.Samples[:len(d.Samples)-1] + "#"
	}
	return d, nil
}
