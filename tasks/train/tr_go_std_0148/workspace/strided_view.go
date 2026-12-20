package stridedview

import (
	"fmt"
	"strconv"
	"strings"
)

func StridedView(raw string) (string, error) {

	h, data, ok := strings.Cut(raw, "\n")
	f := strings.Fields(h)
	if !ok || len(f) != 5 {
		return "", fmt.Errorf("view header")
	}
	v := make([]int, 5)
	for k, w := range f {
		n, e := strconv.Atoi(w)
		if e != nil || n < -1000000 || n > 1000000 {
			return "", fmt.Errorf("parameter range")
		}
		v[k] = n
	}
	base, r, c, rs, cs := v[0], v[1], v[2], v[3], v[4]
	if r < 0 || r > 100 || c < 0 || c > 100 {
		return "", fmt.Errorf("shape")
	}
	if r == 0 || c == 0 {
		return "", nil
	}
	cells := strings.Fields(data)
	var rows []string
	for i := 0; i < r; i++ {
		var row []string
		for j := 0; j < c; j++ {
			p := base + i*cs + j*rs
			if p < 0 || p >= len(cells) {
				return "", fmt.Errorf("view outside storage")
			}
			row = append(row, cells[p])
		}
		rows = append(rows, strings.Join(row, " "))
	}
	return strings.Join(rows, "\n"), nil

}
