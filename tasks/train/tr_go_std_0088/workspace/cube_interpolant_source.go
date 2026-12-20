package cubeinterpolant

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type triple [3]float64
type lattice struct {
	side             int
	min, max, sample triple
	rows             []triple
}

func rgb(f []string) (triple, error) {
	var t triple
	if len(f) != 3 {
		return t, fmt.Errorf("need RGB")
	}
	for i, s := range f {
		n, e := strconv.ParseFloat(s, 64)
		if e != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return t, fmt.Errorf("invalid RGB")
		}
		t[i] = n
	}
	return t, nil
}

func parseCubeInterpolant(raw string) (lattice, error) {

	var g lattice
	seen := map[string]bool{}
	for _, line := range strings.Split(raw, "\n") {
		left, _, _ := strings.Cut(line, "#")
		f := strings.Fields(left)
		if len(f) == 0 {
			continue
		}
		key := f[0]
		switch key {
		case "SAMPLE", "DOMAIN_MIN", "DOMAIN_MAX", "LUT_3D_SIZE":
			if seen[key] || len(g.rows) > 0 {
				return g, fmt.Errorf("out of order or duplicate %s", key)
			}
			seen[key] = true
			if key == "LUT_3D_SIZE" {
				if len(f) != 2 {
					return g, fmt.Errorf("size arity")
				}
				n, e := strconv.Atoi(f[1])
				if e != nil || n < 2 || n > 16 {
					return g, fmt.Errorf("bad size")
				}
				g.side = n
				continue
			}
			t, e := rgb(f[1:])
			if e != nil {
				return g, e
			}
			switch key {
			case "SAMPLE":
				g.sample = t
			case "DOMAIN_MIN":
				g.min = triple{t[0], t[0], t[0]}
			case "DOMAIN_MAX":
				g.max = t
			}
		default:
			t, e := rgb(f)
			if e != nil {
				return g, e
			}
			g.rows = append(g.rows, t)
		}
	}
	if len(seen) != 4 || len(g.rows) != g.side*g.side*g.side {
		return g, fmt.Errorf("incomplete cube")
	}
	for k := range g.min {
		if g.min[k] >= g.max[k] {
			return g, fmt.Errorf("empty channel domain")
		}
	}
	return g, nil

}
