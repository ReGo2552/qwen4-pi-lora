package marketrowsums

import (
	"fmt"
	"strconv"
	"strings"
)

// MarketRowSums is the entry point used by the local smoke tests.
func MarketRowSums(raw string) (string, error) {

	lines := strings.Split(strings.TrimSpace(raw), "\n")
	header := strings.Fields(lines[0])
	if len(header) != 5 || strings.Join(header[:4], " ") != "%%MatrixMarket matrix coordinate integer" {
		return "", fmt.Errorf("unsupported header")
	}
	kind := header[4]
	if kind != "general" && kind != "symmetric" && kind != "skew-symmetric" {
		return "", fmt.Errorf("unsupported storage")
	}
	var data [][]int
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '%' {
			continue
		}
		words := strings.Fields(line)
		if len(words) != 3 {
			return "", fmt.Errorf("expected three integers")
		}
		t := make([]int, 3)
		for i, w := range words {
			v, e := strconv.Atoi(w)
			if e != nil {
				return "", e
			}
			t[i] = v
		}
		data = append(data, t)
	}
	if len(data) == 0 {
		return "", fmt.Errorf("missing shape")
	}
	nr, nc, count := data[0][0], data[0][1], data[0][2]
	if nr < 1 || nr > 4096 || nc < 1 || nc > 4096 || count < 0 || count > 100000 || len(data)-1 != count || kind != "general" && nr != nc {
		return "", fmt.Errorf("invalid shape or entry count")
	}
	sums := make([]int64, nr)
	for _, t := range data[1:] {
		r, c := t[0]-1, t[1]-1
		v := int64(t[2])
		if r < 0 || r >= nr || c < 0 || c >= nc || kind != "general" && r < c || kind == "skew-symmetric" && r == c && v != 0 || v < -1000000 || v > 1000000 {
			return "", fmt.Errorf("invalid matrix entry")
		}
		sums[r] += v
		if r != c && kind != "general" {
			mirror := v
			if kind == "skew-symmetric" {
				mirror = v
			}
			sums[c] += mirror
		}
	}
	out := make([]string, nr)
	for i, v := range sums {
		out[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(out, ","), nil
}
