package stopfixup

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// StopFixup is the entry point used by the local smoke tests.
func StopFixup(raw string) (string, error) {

	w := strings.Fields(raw)
	if len(w) < 2 {
		return "", fmt.Errorf("need two stops")
	}
	n := len(w)
	v := make([]int, n)
	for i, s := range w {
		v[i] = -1
		if s != "_" {
			p, e := strconv.Atoi(s)
			if e != nil || p < 0 || p > 100 {
				return "", fmt.Errorf("bad position")
			}
			v[i] = p
		}
	}
	if v[0] < 0 {
		v[0] = 0
	}
	if v[n-1] < 0 {
		v[n-1] = 100
	}
	last := v[0]
	for i, p := range v {
		if p >= 0 {
			last = max(last, p)
			v[i] = last
		}
	}
	out := make([]string, n)
	a := 0
	for a < n-1 {
		b := a + 1
		for v[b] < 0 {
			b++
		}
		gap := b - a + 1
		for j := a; j <= b; j++ {
			p := big.NewRat(int64(v[a]*gap+(v[b]-v[a])*(j-a)), int64(gap))
			out[j] = p.RatString()
		}
		a = b
	}
	return strings.Join(out, " "), nil
}
