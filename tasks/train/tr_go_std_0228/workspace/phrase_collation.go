package phrasecollation

import (
	"fmt"
	"sort"
	"strings"
)

func labelLess(a, b string) bool {
	lower := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r >= 'A' && r <= 'Z' {
				r += 'a' - 'A'
			}
			return r
		}, s)
	}
	a = lower(a)
	b = lower(b)
	digits := func(s string) int {
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		return i
	}
	for a != "" && b != "" {
		na, nb := digits(a), digits(b)
		if na > 0 && nb > 0 {
			u, v := a[:na], b[:nb]
			a, b = a[na:], b[nb:]
			x, y := strings.TrimLeft(u, "0"), strings.TrimLeft(v, "0")
			if len(x) != len(y) {
				return len(x) < len(y)
			}
			if x != y {
				return x < y
			}
			if len(u) != len(v) {
				return len(u) < len(v)
			}
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return a == "" && b != ""
}

// PhraseCollation is the entry point used by the local smoke tests.
func PhraseCollation(raw string) (string, error) {

	var rows []string
	for _, line := range strings.Split(raw, "\n") {
		if strings.ContainsRune(line, 0) {
			return "", fmt.Errorf("NUL in label")
		}
		if line != "" {
			rows = append(rows, line)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return labelLess(rows[i], rows[j]) })
	return strings.Join(rows, "\n"), nil
}
