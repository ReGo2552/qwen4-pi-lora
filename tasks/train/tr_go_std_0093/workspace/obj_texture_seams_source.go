package objtextureseams

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type corner struct{ v, uv int }

func objIndex(s string, seen int) (int, error) {
	n, e := strconv.Atoi(s)
	if e != nil || n == 0 {
		return 0, fmt.Errorf("bad OBJ index")
	}
	if n < 0 {
		n = seen + 1 + n
	}
	if n < 1 || n > seen {
		return 0, fmt.Errorf("OBJ index outside table")
	}
	return n, nil
}

func parseObjTextureSeams(raw string) ([]corner, error) {

	var corners []corner
	verts, uv := 0, 0
	for _, line := range strings.Split(raw, "\n") {
		line, _, _ = strings.Cut(line, "#")
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "v", "vt":
			n := 4
			if f[0] == "vt" {
				n = 3
			}
			if len(f) != n {
				return nil, fmt.Errorf("coordinate arity")
			}
			for _, w := range f[1:] {
				x, e := strconv.ParseFloat(w, 64)
				if e != nil || math.IsNaN(x) || math.IsInf(x, 0) {
					return nil, fmt.Errorf("invalid coordinate")
				}
			}
			if f[0] == "v" {
				verts++
			} else {
				uv++
			}
		case "f":
			if len(f) < 4 {
				return nil, fmt.Errorf("too few corners")
			}
			for _, w := range f[1:] {
				a, b, ok := strings.Cut(w, "/")
				if !ok {
					return nil, fmt.Errorf("missing texture index")
				}
				v, e := objIndex(a, verts)
				if e != nil {
					return nil, e
				}
				u, e := objIndex(b, verts)
				if e != nil {
					return nil, e
				}
				corners = append(corners, corner{v, u})
			}
		}
	}
	return corners, nil

}
