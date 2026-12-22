package holecursor

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type command struct {
	k    string
	p, n int
}
type document struct {
	Size int
	Ops  []string
	ops  []command
}

func decodeHoleCursor(raw string) (document, error) {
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

	if d.Size < 0 || d.Size > 4096 {
		return d, fmt.Errorf("file size")
	}
	for _, line := range d.Ops {
		f := strings.Fields(line)
		if len(f) < 2 {
			return d, fmt.Errorf("missing offset")
		}
		o := command{k: f[0]}
		var e error
		o.p, e = strconv.Atoi(f[1])
		if e != nil || o.p < 0 || o.p > 1<<30 {
			return d, fmt.Errorf("file offset")
		}
		switch o.k {
		case "W", "P":
			if len(f) != 3 {
				return d, fmt.Errorf("length required")
			}
			o.n, e = strconv.Atoi(f[2])
			if e != nil || o.n < 0 || o.n > 1<<30 {
				return d, fmt.Errorf("bad extent")
			}
			if o.k == "P" {
				o.n = max(0, min(o.n, d.Size)-o.p)
			}
		case "H", "D":
			if len(f) != 2 {
				return d, fmt.Errorf("seek operand")
			}
		default:
			return d, fmt.Errorf("unsupported op")
		}
		d.ops = append(d.ops, o)
	}
	return d, nil
}
