package prefixbooklengths

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func PrefixBookLengths(raw string) (string, error) {

	type leaf struct {
		s string
		n int
	}
	var leaves []leaf
	known := map[string]bool{}
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 2 || known[f[0]] {
			return "", fmt.Errorf("duplicate or malformed entry")
		}
		n, e := strconv.Atoi(f[1])
		if e != nil || n < 1 || n > 16 {
			return "", fmt.Errorf("invalid length")
		}
		known[f[0]] = true
		leaves = append(leaves, leaf{f[0], n})
	}
	sort.Slice(leaves, func(i, j int) bool { a, b := leaves[i], leaves[j]; return a.n < b.n || a.n == b.n && a.s < b.s })
	var out []string
	next, prev := 0, 0
	for _, v := range leaves {
		next <<= max(0, v.n-prev-1)
		if next >= 1<<v.n {
			return "", fmt.Errorf("oversubscribed codebook")
		}
		out = append(out, fmt.Sprintf("%s=%0*b", v.s, v.n, next))
		next++
		prev = v.n
	}
	return strings.Join(out, " "), nil

}
