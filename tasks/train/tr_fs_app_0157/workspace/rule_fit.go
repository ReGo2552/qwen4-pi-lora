package main

import (
	"math/big"
	"strconv"
	"strings"
)

func readRuleFit(raw string) []string {

	var n, sx, sy, sxx, sxy int64
	for _, line := range records(raw) {
		p := strings.Fields(line)
		if len(p) != 2 {
			continue
		}
		x, e := strconv.ParseInt(p[0], 10, 64)
		y, z := strconv.ParseInt(p[1], 10, 64)
		if e != nil || z != nil || x < -1000 || x > 1000 || y < -1000 || y > 1000 {
			continue
		}
		n++
		sx += x
		sy += y
		sxx += x * x
		sxy += x * y
	}
	den := n*sxx - sx*sx
	if n < 2 || den == 0 {
		return []string{"undefined"}
	}
	slope := n*sxy - sx*sy
	fraction := func(a, b int64) string { q := big.NewRat(a, b); return q.Num().String() + "/" + q.Denom().String() }
	return []string{"slope:" + fraction(slope, den), "offset:" + fraction(sy*den+sx*slope, n*den)}

}

func records(s string) []string {
	var out []string
	for _, part := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if val := strings.TrimSpace(part); val != "" {
			out = append(out, val)
		}
	}
	return out
}
