package xlfdface

import (
	"fmt"
	"strconv"
	"strings"
)

// XlfdFace is the entry point used by the local smoke tests.
func XlfdFace(raw string) (string, error) {

	s, ok := strings.CutPrefix(strings.TrimSpace(raw), "-")
	if !ok {
		return "", fmt.Errorf("not an XLFD")
	}
	f := strings.FieldsFunc(s, func(r rune) bool { return r == '-' })
	if len(f) != 14 || f[1] == "" {
		return "", fmt.Errorf("expected 14 fixed fields")
	}
	for _, i := range []int{6, 7} {
		if f[i] == "*" {
			continue
		}
		for _, r := range f[i] {
			if r < '0' || r > '9' {
				return "", fmt.Errorf("invalid numeric field")
			}
		}
		n, e := strconv.Atoi(f[i])
		if e != nil {
			return "", e
		}
		if i == 7 {
			f[i] = fmt.Sprintf("%d.%d", n/10, n%10)
		}
	}
	return fmt.Sprintf("%s|%s|%s|%s|%s-%s", f[1], f[2], f[6], f[7], f[12], f[13]), nil
}
