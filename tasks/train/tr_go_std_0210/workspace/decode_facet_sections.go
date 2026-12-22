package facetsections

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"strings"
)

type document struct {
	Level     int
	Triangles [][][]int
}
type pt struct{ x, y *big.Rat }

func cut(a, b []int, z int) pt {
	one := func(axis int) *big.Rat {
		return big.NewRat(int64((a[axis]*(b[2]-z) + b[axis]*(z-a[2]))), int64(b[2]-a[2]))
	}
	return pt{one(0), one(1)}
}
func (p pt) text() string { return p.x.RatString() + "," + p.y.RatString() }
func decodeFacetSections(raw string) (document, error) {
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

	if d.Level <= -10000 || d.Level > 10000 {
		return d, fmt.Errorf("level range")
	}
	for _, t := range d.Triangles {
		if len(t) != 3 {
			return d, fmt.Errorf("triangle arity")
		}
		for _, v := range t {
			if len(v) != 3 {
				return d, fmt.Errorf("point arity")
			}
			for _, n := range v {
				if n < -10000 || n > 10000 {
					return d, fmt.Errorf("coordinate range")
				}
			}
		}
	}
	return d, nil
}
