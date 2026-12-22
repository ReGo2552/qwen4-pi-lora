package arearectangles

import (
	"fmt"
	"sort"
	"strings"
)

// AreaRectangles is the entry point used by the local smoke tests.
func AreaRectangles(raw string) (string, error) {

	var rows [][]string
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		w := strings.Fields(line)
		if len(w) == 0 || len(rows) > 0 && len(w) != len(rows[0]) {
			return "", fmt.Errorf("nonrectangular grid")
		}
		for i, s := range w {
			if strings.Trim(s, ".") == "" {
				w[i] = ""
				continue
			}
			for _, r := range s {
				if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
					return "", fmt.Errorf("bad area name")
				}
			}
		}
		rows = append(rows, w)
	}
	type box struct{ r, c, b, z int }
	bs := map[string]box{}
	for i, line := range rows {
		for j, s := range line {
			if s == "" {
				continue
			}
			v, ok := bs[s]
			if !ok {
				v = box{i, j, i, j}
			}
			v.c = min(v.c, j)
			v.b = max(v.b, i)
			v.z = max(v.z, j)
			bs[s] = v
		}
	}
	var keys []string
	for k := range bs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []string
	for _, key := range keys {
		v := bs[key]
		for r := v.r; r < v.b; r++ {
			for c := v.c; c <= v.z; c++ {
				if rows[r][c] != key {
					return "", fmt.Errorf("hole in area %s", key)
				}
			}
		}
		out = append(out, fmt.Sprintf("%s:%d,%d:%dx%d", key, v.r, v.c, v.b-v.r+1, v.z-v.c+1))
	}
	return strings.Join(out, ";"), nil
}
